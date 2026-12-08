package app

import "github.com/xptea/voiddrop/internal/tailnet"

// TailscaleGet is where to get Tailscale.
const TailscaleGet = "https://tailscale.com/download"

// TailscaleProblem is what keeps VoidDrop from reaching other devices:
// Tailscale not installed, not running or not signed in. It is Running
// otherwise, and while Tailscale hasn't been read yet.
func (st *State) TailscaleProblem() tailnet.State {
	switch s := st.Net.Status.Get().State; s {
	case tailnet.NotInstalled, tailnet.Stopped, tailnet.NeedsLogin:
		return s
	}
	return tailnet.Running
}

// CheckTailscale reads Tailscale and the devices again, now.
func (st *State) CheckTailscale() {
	st.ReadNet()
	if st.Rescan != nil {
		st.Rescan()
	}
}

// OpenURL opens url in the browser.
func (st *State) OpenURL(url string) {
	if st.Platform != nil {
		_ = st.Platform.OpenURL(url)
	}
}
