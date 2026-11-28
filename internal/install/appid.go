package install

// AppID is Jailcat's application ID (SPEC §3.2). It is the app ID of the window, so the
// Wayland app_id and the X11 WM_CLASS match it, and the id of Jailcat's menu entry in
// soft.toml, so the desktop ties the window to that entry.
const AppID = "io.github.rm4n0s.jailcat"
