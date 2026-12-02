package web

import "testing"

// Headless chromium introduces itself as HeadlessChrome, and that one word is
// what a site that turns away automation reads first. Everything else in the
// string is true of the browser that is running, so the word is all that goes.
// The version is the installed one: a Chrome string that disagrees with the
// browser behind it is a second tell rather than a fix for the first.
func TestTheUserAgentIsTheInstalledChromeWithoutHeadless(t *testing.T) {
	const want = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 " +
		"(KHTML, like Gecko) Chrome/140.0.0.0 Safari/537.36"
	for _, c := range []struct{ name, banner string }{
		{"debian's banner", "Chromium 140.0.7339.185 built on Debian GNU/Linux 12 (bookworm)\n"},
		{"a bare version", "Chromium 140.0.7339.185"},
		{"google's own build", "Google Chrome 140.0.7339.80 "},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := userAgentFor(c.banner); got != want {
				t.Errorf("userAgentFor(%q) = %q, want %q", c.banner, got, want)
			}
		})
	}
}

// A banner that names no version gives no string at all, and the browser keeps
// its own. Inventing a version would be guessing at the one thing the string is
// supposed to agree with.
func TestABannerWithNoVersionGivesNoUserAgent(t *testing.T) {
	for _, banner := range []string{"", "chromium: command not found", "Chromium built on Debian"} {
		if got := userAgentFor(banner); got != "" {
			t.Errorf("userAgentFor(%q) = %q, want nothing", banner, got)
		}
	}
}

// A headless browser fills its error output with complaints about a desktop
// that is not there. Quoted from the top, they were all an error ever showed.
func TestABrowsersDesktopComplaintsAreLeftOutOfItsError(t *testing.T) {
	const noise = "[20931:20962:1202/094121.775931:ERROR:dbus/bus.cc:405] Failed to connect to the bus: " +
		"Failed to connect to socket /run/dbus/system_bus_socket: No such file or directory\n" +
		"[24715:24715:1202/094611.619288:ERROR:dbus/object_proxy.cc:572] Failed to call method: x\n" +
		"[24715:24755:1202/094611.810744:ERROR:content/browser/zygote_host/zygote_host_impl_linux.cc:312] " +
		"Failed to adjust OOM score of renderer with pid 24839: Permission denied (13)\n"
	const cause = "[1:2:ERROR:net/x.cc:1] handshake failed; net_error -202"
	if got := said(noise+cause+"\n"+noise, 400); got != cause {
		t.Errorf("said = %q, want %q", got, cause)
	}
	if got := said(noise, 400); got != "it gave no reason" {
		t.Errorf("said of noise alone = %q", got)
	}
}
