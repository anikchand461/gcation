package ui

import (
	"context"
	"errors"
	"fmt"
	"image"
	"strings"
	"time"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"

	"gcation/mobile/internal/update"
)

const updateCheckEvery = 72 * time.Hour

// appUpdateState is the app's update check and install flow, shown on Profile.
type appUpdateState struct {
	checking    bool
	downloading bool
	installing  bool
	hasUpdate   bool
	latest      update.Release
	progress    float64 // 0..1 while downloading
	staged      string  // version downloaded and waiting for the installer
	lastCheck   time.Time
	checked     bool
}

// initUpdate cleans up an old staged APK and offers any newer version that was
// already downloaded in an earlier session.
func (a *App) initUpdate() {
	update.ApplyStaged()
	if v, ok := update.Staged(); ok && update.Newer(v, update.Version) {
		a.appUpdate.hasUpdate = true
		a.appUpdate.latest = update.Release{Version: v}
		a.appUpdate.staged = v
	}
}

func (a *App) hasAppUpdate() bool { return a.appUpdate.hasUpdate }

// onTopUpdateTap handles taps on the top-bar update icon: checks for updates,
// or downloads and installs when an update is already available.
func (a *App) onTopUpdateTap() {
	st := &a.appUpdate
	switch {
	case st.checking:
		a.toast("Checking for updates…", false)
	case st.downloading:
		a.toast(fmt.Sprintf("Downloading update… %d%%", int(st.progress*100)), false)
	case st.installing:
		a.toast("Opening installer…", false)
	case st.hasUpdate:
		a.installUpdate()
	default:
		a.checkForUpdates(true)
	}
}

// barUpdateButton renders the two-rounded-arrows update icon in the top bar.
func (a *App) barUpdateButton() layout.FlexChild {
	st := &a.appUpdate
	return layout.Rigid(func(gtx C) D {
		return a.topUpdateBtn.Layout(gtx, func(gtx C) D {
			s := gtx.Dp(44)
			gtx.Constraints = layout.Exact(image.Pt(s, s))
			if a.topUpdateBtn.Pressed() {
				fillRound(gtx, image.Pt(s, s), 22, a.th.P.Lav)
			}
			c := a.th.P.Ink2
			if st.checking || st.downloading || st.installing || st.hasUpdate {
				c = a.th.P.Accent
			}
			layout.Center.Layout(gtx, func(gtx C) D { return iconSized(gtx, icRefresh, 24, c) })
			if st.hasUpdate {
				d := gtx.Dp(9)
				st := pushOffset(gtx, image.Pt(s-d-gtx.Dp(7), gtx.Dp(7)))
				fillRound(gtx, image.Pt(d, d), 5, rgb(0xe5484d))
				st.Pop()
			}
			return D{Size: image.Pt(s, s)}
		})
	})
}

// maybeCheckUpdate checks the website once when someone opens the app, then
// automatically every three days while the app stays open. Automatic checks
// do not repeat when the app is only brought back from the background.
func (a *App) maybeCheckUpdate(gtx C) {
	st := &a.appUpdate
	if a.win == nil || st.checking || st.downloading || st.installing {
		return
	}
	now := time.Now()
	if st.lastCheck.IsZero() || now.Sub(st.lastCheck) >= updateCheckEvery {
		a.checkForUpdates(false)
		return
	}
	gtx.Execute(op.InvalidateCmd{At: st.lastCheck.Add(updateCheckEvery)})
}

// checkForUpdates asks the website's downloads/version.json whether a newer
// version exists. manual adds a toast for the result.
func (a *App) checkForUpdates(manual bool) {
	st := &a.appUpdate
	if st.checking || st.downloading || st.installing {
		return
	}
	st.checking = true
	if a.win != nil {
		a.win.Invalidate()
	}
	web := a.webURL
	a.async(func() func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		rel, err := update.Latest(ctx, web)
		return func() {
			st.checking = false
			st.lastCheck = time.Now()
			if err != nil {
				if manual {
					msg := "Could not check for updates. Check your connection and try again."
					if errors.Is(err, context.DeadlineExceeded) {
						msg = "Checking for updates timed out. Check your connection."
					}
					a.toast(msg, true)
				}
				return
			}
			st.checked = true
			stagedVersion, staged := update.Staged()
			switch {
			case update.Newer(rel.Version, update.Version):
				st.hasUpdate, st.latest = true, rel
				if staged && stagedVersion == rel.Version {
					st.staged = stagedVersion
				}
				if manual {
					a.toast("Version "+rel.Version+" is available.", false)
				}
			case staged && update.Newer(stagedVersion, update.Version):
				// The website has an older file than the APK already downloaded here.
				st.hasUpdate = true
				if st.latest.Version == "" || st.latest.Version == stagedVersion {
					st.latest.Version = stagedVersion
				}
				st.staged = stagedVersion
				if manual {
					a.toast("Version "+stagedVersion+" is ready to install.", false)
				}
			default:
				st.hasUpdate, st.latest, st.staged = false, update.Release{}, ""
				if manual {
					a.toast("You have the latest version.", false)
				}
			}
		}
	})
}

// installUpdate downloads the new version from the G-CATION website and asks
// Android to install it. A staged download just reopens the installer.
func (a *App) installUpdate() {
	st := &a.appUpdate
	if st.checking || st.downloading || st.installing || !st.hasUpdate {
		return
	}
	rel := st.latest
	if v, ok := update.Staged(); ok && rel.Version != "" && v == rel.Version {
		st.staged, st.installing = v, true
		if a.win != nil {
			a.win.Invalidate()
		}
		a.async(func() func() {
			err := update.Install()
			return func() {
				st.installing = false
				if err != nil {
					a.toast("Could not open the installer: "+err.Error(), true)
				}
			}
		})
		return
	}
	if !update.CanInstall() {
		link := rel.URL
		if link == "" {
			link = strings.TrimRight(a.webURL, "/") + "/#app"
		}
		a.open(link)
		return
	}
	if rel.URL == "" {
		a.checkForUpdates(true)
		return
	}
	st.downloading, st.progress = true, 0
	if a.win != nil {
		a.win.Invalidate()
	}
	a.async(func() func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		err := update.DownloadAndInstall(ctx, rel, func(done, total int64) {
			frac := float64(0)
			if total > 0 {
				frac = float64(done) / float64(total)
			}
			frac = max(0, min(1, frac))
			a.post(func() { a.appUpdate.progress = frac })
		})
		stagedVersion, staged := update.Staged()
		return func() {
			st.downloading = false
			if staged && stagedVersion == rel.Version {
				st.staged = stagedVersion
				st.hasUpdate = true
				st.latest = rel
			}
			if err != nil {
				st.progress = 0
				if errors.Is(err, context.DeadlineExceeded) {
					a.toast("The update download timed out. Try again.", true)
				} else {
					a.toast("Could not install the update: "+err.Error(), true)
				}
				return
			}
			st.progress = 1
			a.toast("Update downloaded. Confirm the install to finish.", false)
		}
	})
}

// appUpdateCard shows the current version with a Check update button, and the
// option to download and install when a newer version is available.
func (a *App) appUpdateCard(gtx C) D {
	st := &a.appUpdate
	if a.updateCheck.Clicked(gtx) {
		a.checkForUpdates(true)
	}
	if a.updateInstall.Clicked(gtx) {
		a.installUpdate()
	}
	return a.th.card(gtx, 16, func(gtx C) D {
		kids := []layout.FlexChild{
			layout.Rigid(func(gtx C) D {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx C) D {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(func(gtx C) D {
								return a.th.label(gtx, "G-CATION app", textOpt{size: 12.5, weight: font.SemiBold, color: a.th.P.Muted})
							}),
							layout.Rigid(vspace(2)),
							layout.Rigid(func(gtx C) D {
								return a.th.label(gtx, "Version "+update.Version, textOpt{size: 16, weight: font.Bold})
							}),
						)
					}),
					layout.Rigid(hspace(10)),
					layout.Rigid(func(gtx C) D {
						return a.th.button(gtx, &a.updateCheck, "Check update", btnOpt{
							kind: btnOutline, small: true, icon: icRefresh, busy: st.checking, busyLabel: "Checking…",
						})
					}),
				)
			}),
		}
		if st.hasUpdate {
			label := "Install new version"
			if st.downloading {
				label = fmt.Sprintf("Downloading… %d%%", int(st.progress*100))
			} else if st.installing {
				label = "Opening installer…"
			}
			staged := st.latest.Version != "" && st.staged == st.latest.Version
			kids = append(kids,
				layout.Rigid(vspace(12)),
				layout.Rigid(func(gtx C) D {
					return tinted(gtx, a.th.P.Lav, 14, 12, func(gtx C) D {
						box := []layout.FlexChild{
							layout.Rigid(func(gtx C) D {
								return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
									layout.Rigid(func(gtx C) D { return iconSized(gtx, icDownload, 18, a.th.P.Accent) }),
									layout.Rigid(hspace(8)),
									layout.Flexed(1, func(gtx C) D {
										return a.th.label(gtx, "New version "+st.latest.Version+" is available", textOpt{size: 13.5, weight: font.Bold, color: a.th.P.Accent, maxLines: 2})
									}),
								)
							}),
							layout.Rigid(vspace(4)),
							layout.Rigid(func(gtx C) D {
								sub := "Downloads from the G-CATION website."
								if staged {
									sub = "Downloaded. Tap install and confirm Android's prompt."
								}
								return a.th.muted(gtx, sub, 12)
							}),
						}
						if st.downloading {
							box = append(box,
								layout.Rigid(vspace(10)),
								layout.Rigid(func(gtx C) D {
									return a.th.progress(gtx, float32(st.progress), a.th.P.Line2, a.th.P.Accent, a.th.P.Violet)
								}),
							)
						}
						box = append(box,
							layout.Rigid(vspace(10)),
							layout.Rigid(func(gtx C) D {
								return a.th.button(gtx, &a.updateInstall, label, btnOpt{
									full: true, kind: btnPrimary, icon: icDownload, busy: st.downloading || st.installing, busyLabel: label,
								})
							}),
						)
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx, box...)
					})
				}),
			)
		} else if st.checked && !st.checking {
			kids = append(kids,
				layout.Rigid(vspace(8)),
				layout.Rigid(func(gtx C) D { return a.th.muted(gtx, "You're on the latest version.", 12) }),
			)
		}
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, kids...)
	})
}
