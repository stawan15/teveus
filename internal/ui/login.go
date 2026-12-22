package ui

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/stawan15/teveus/internal/agent"
)

type loginResultMsg struct {
	p    agent.Provider
	cred agent.Credential
	n    int
	err  error
	save bool
}

// hasAPICredentials reports whether any API provider has a saved or
// environment key (local servers don't count: they may not be running).
func hasAPICredentials() bool {
	s := agent.NewStore(configDir())
	for _, p := range agent.Providers {
		if _, src, _ := s.Lookup(p); src == agent.FromStore || src == agent.FromEnv {
			return true
		}
	}
	return false
}

func (m *Model) store() *agent.Store { return agent.NewStore(configDir()) }

func providerStatus(s *agent.Store, p agent.Provider) (string, bool) {
	cred, src, env := s.Lookup(p)
	switch src {
	case agent.FromStore:
		if p.ID == "opencode" {
			return "✓ OpenCode " + openCodePlanName(cred.BaseURL), true
		}
		return "✓ connected", true
	case agent.FromEnv:
		if p.ID == "opencode" {
			return "✓ from $" + env + " · Console", true
		}
		return "✓ from $" + env, true
	case agent.FromLocal:
		return "local server, no key needed", false
	}
	switch {
	case p.Browser:
		return "browser login or API key", false
	case p.Custom:
		return "any OpenAI-compatible endpoint", false
	case p.ID == "opencode":
		return "Console or Go · API key", false
	}
	return "API key", false
}

// openCodePlanName reads the plan from the base URL saved at login.
func openCodePlanName(base string) string {
	if strings.HasSuffix(strings.TrimRight(base, "/"), "/go") {
		return "Go"
	}
	return "Console"
}

// openLogin lists providers with their status; "/login openai" jumps
// straight to one.
func (m *Model) openLogin(arg string) tea.Cmd {
	if p, ok := agent.ProviderByID(strings.ToLower(arg)); ok {
		return m.loginProvider(p)
	}
	for _, p := range agent.SearchProviders {
		if p.ID == strings.ToLower(arg) {
			m.keyInput(p)
			return nil
		}
	}
	s := m.store()
	var cs []choice
	for _, p := range agent.Providers {
		p := p
		status, ok := providerStatus(s, p)
		label := p.Name
		if ok {
			label = "● " + label
		}
		cs = append(cs, choice{label: label, value: p.ID, desc: status,
			run: func(m *Model) tea.Cmd { return m.loginProvider(p) }})
	}
	for _, p := range agent.SearchProviders {
		p := p
		status, ok := providerStatus(s, p)
		label := p.Name
		if ok {
			label = "● " + label
		}
		cs = append(cs, choice{label: label, value: p.ID, desc: status + " · web search", group: "Web search",
			run: func(m *Model) tea.Cmd { m.keyInput(p); return nil }})
	}
	m.openPicker("Connect a provider", cs, 0)
	return nil
}

func (m *Model) loginProvider(p agent.Provider) tea.Cmd {
	switch {
	case p.NoKey:
		m.note("checking "+p.Name+"…", true)
		return verify(p, agent.Credential{}, false)
	case p.Custom:
		m.openInput("Custom provider: base URL", "OpenAI-compatible API root, e.g. https://api.together.xyz/v1", false,
			func(m *Model, base string) tea.Cmd {
				base = strings.TrimRight(strings.TrimSpace(base), "/")
				if base == "" {
					return nil
				}
				m.openInput("Custom provider: API key", "Leave empty if the endpoint needs no key. Stored only on this machine.", true,
					func(m *Model, key string) tea.Cmd {
						m.note("checking "+base+"…", true)
						return verify(p, agent.Credential{Key: strings.TrimSpace(key), BaseURL: base}, true)
					})
				return nil
			})
		return nil
	case p.Browser:
		m.openPicker(p.Name, []choice{
			{label: "Log in with browser", desc: "recommended: approve in the browser, no copy-paste",
				run: func(m *Model) tea.Cmd { return m.browserLogin(p) }},
			{label: "Paste an API key", desc: p.KeyURL,
				run: func(m *Model) tea.Cmd { m.keyInput(p); return nil }},
		}, 0)
		return nil
	case p.ID == "opencode":
		m.openPicker("OpenCode plan", []choice{
			{label: "OpenCode Go", desc: "$10 or $40/month · included usage",
				run: func(m *Model) tea.Cmd {
					return m.openCodeKey(p, "Go", "https://opencode.ai/inference/go")
				}},
			{label: "OpenCode Console", desc: "pay-as-you-go credits · free models need OpenCode",
				run: func(m *Model) tea.Cmd {
					return m.openCodeKey(p, "Console", "https://opencode.ai/inference")
				}},
		}, 0)
		return nil
	}
	m.keyInput(p)
	return nil
}

func (m *Model) keyInput(p agent.Provider) {
	hint := "Stored in ~/.config/teveus/auth.json, readable only by you."
	if p.KeyURL != "" {
		hint = "Create one at " + p.KeyURL + " · " + hint
	}
	m.openInput(p.Name+" API key", hint, true, func(m *Model, key string) tea.Cmd {
		key = strings.TrimSpace(key)
		if key == "" {
			return nil
		}
		m.note("checking key…", true)
		return verify(p, agent.Credential{Key: key}, true)
	})
}

// openCodeKey asks for an OpenCode API key and remembers which plan it is
// for, since Console and Go use different base URLs.
func (m *Model) openCodeKey(p agent.Provider, plan, base string) tea.Cmd {
	pp := p
	pp.Name = p.Name + " " + plan
	hint := "Create one at " + p.KeyURL + " · stored in ~/.config/teveus/auth.json, readable only by you."
	m.openInput(pp.Name+" API key", hint, true, func(m *Model, key string) tea.Cmd {
		key = strings.TrimSpace(key)
		if key == "" {
			return nil
		}
		m.note("checking "+pp.Name+"…", true)
		cred := agent.Credential{Key: key, BaseURL: base}
		return func() tea.Msg {
			n, err := agent.Verify(context.Background(), pp, cred)
			return loginResultMsg{p: pp, cred: cred, n: n, err: err, save: true}
		}
	})
	return nil
}

func (m *Model) browserLogin(p agent.Provider) tea.Cmd {
	m.note("finish logging in in your browser…", true)
	return func() tea.Msg {
		key, err := agent.OpenRouterLogin(context.Background(), agent.OpenBrowser)
		if err != nil {
			return loginResultMsg{p: p, err: err}
		}
		cred := agent.Credential{Key: key}
		n, err := agent.Verify(context.Background(), p, cred)
		return loginResultMsg{p: p, cred: cred, n: n, err: err, save: true}
	}
}

// verify checks a credential against the provider before anything is saved.
func verify(p agent.Provider, cred agent.Credential, save bool) tea.Cmd {
	return func() tea.Msg {
		n, err := agent.Verify(context.Background(), p, cred)
		return loginResultMsg{p: p, cred: cred, n: n, err: err, save: save}
	}
}

func (m *Model) handleLogin(r loginResultMsg) tea.Cmd {
	if r.err != nil {
		m.add(&block{kind: kindError, text: fmt.Sprintf("Couldn't connect to %s: %v", r.p.Name, r.err)})
		m.refresh()
		return nil
	}
	if r.save {
		if err := m.store().Save(r.p.ID, r.cred); err != nil {
			m.add(&block{kind: kindError, text: "saving credentials: " + err.Error()})
			m.refresh()
			return nil
		}
	}
	if r.p.IsSearch() {
		m.note("✓ "+r.p.Name+" connected · web search is ready", true)
		if eng, ok := m.client.(*agent.Engine); ok {
			eng.Reload()
		}
		return nil
	}
	m.note(fmt.Sprintf("✓ %s connected · %d models", r.p.Name, r.n), true)
	return m.providersChanged()
}

// providersChanged refreshes the API engine's models, starting the engine
// after the user connects their first provider.
func (m *Model) providersChanged() tea.Cmd {
	if m.engine != "api" {
		m.engine = "api"
		if m.model == "" {
			m.model = m.settings.APIModel
		}
		return m.start("")
	}
	if eng, ok := m.client.(*agent.Engine); ok {
		m.promptedModel = false
		eng.Reload()
	}
	return nil
}

func (m *Model) openLogout() {
	s := m.store()
	var cs []choice
	for _, p := range agent.Providers {
		p := p
		if _, src, _ := s.Lookup(p); src != agent.FromStore {
			continue
		}
		cs = append(cs, choice{label: p.Name, value: p.ID, desc: "remove saved key", run: func(m *Model) tea.Cmd {
			// Removing a login is easy to do by accident and tedious to
			// redo, so confirm, with "keep" as the default.
			m.openPicker("Remove the saved "+p.Name+" login?", []choice{
				{label: "Keep it", desc: "go back", run: func(m *Model) tea.Cmd { return nil }},
				{label: "Remove", desc: "you'll need /login again to use " + p.Name, run: func(m *Model) tea.Cmd {
					s.Delete(p.ID)
					m.note(p.Name+" login removed", true)
					return m.providersChanged()
				}},
			}, 0)
			return nil
		}})
	}
	if len(cs) == 0 {
		m.note("no saved keys (keys from environment variables can't be removed here)", false)
		return
	}
	m.openPicker("Log out", cs, 0)
}

// openInput shows a one-line text field in the popup, masked for secrets.
func (m *Model) openInput(title, hint string, masked bool, submit func(m *Model, v string) tea.Cmd) {
	m.pop = popup{mode: popInput, title: title, hint: hint, masked: masked, submit: submit}
	m.layout()
}
