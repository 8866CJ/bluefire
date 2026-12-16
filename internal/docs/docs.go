// Package docs generates the competitor README and the coach's answer key
// from a resolved scenario. Output depends only on the scenario and seed.
package docs

import (
	"fmt"
	"html"
	"sort"
	"strings"

	"bluefire/internal/check"
	"bluefire/internal/rng"
	"bluefire/internal/scenario"
)

type item struct {
	def     scenario.CheckDef
	desc    check.Desc
	penalty bool
	cat     string
}

func items(r *scenario.Resolved) []item {
	var out []item
	for i := range r.Checks {
		if m, t := scenario.Module(&r.Checks[i], &r.Facts); m != nil {
			out = append(out, item{r.Checks[i], m.Describe(), t.Penalty, t.Category})
		}
	}
	return out
}

var servicePhrase = map[string]string{
	"ssh":        "Administrators manage this machine remotely, so the OpenSSH server must remain installed and reachable.",
	"vsftpd":     "Partners still exchange files with us over FTP; the FTP server (vsftpd) must remain operational.",
	"apache2":    "The company's public website is served by Apache from this machine and must stay online.",
	"nginx":      "The company's public website is served by nginx from this machine and must stay online.",
	"samba":      "Departments share documents through Samba file shares hosted here; file sharing must keep working.",
	"mysql":      "The order database (MySQL/MariaDB) lives on this machine and must stay available to the application.",
	"mariadb":    "The order database (MariaDB) lives on this machine and must stay available to the application.",
	"x2goserver": "Remote staff reach their desktops through X2Go, which must keep running.",
	"rdp":        "Staff connect to this machine with Remote Desktop, which must remain available.",
	"iis":        "The intranet site is hosted in IIS on this machine and must stay online.",
	"ftp":        "Partners still exchange files with us over FTP; the FTP service must remain operational.",
	"smb":        "Departments rely on the file shares hosted here; file and printer sharing must keep working.",
	"dns":        "This machine answers DNS queries for the office and must keep doing so.",
	"ad":         "This server is the organization's domain controller: Active Directory, Kerberos sign-in and the domain's DNS must keep working.",
	"bind9":      "This machine answers DNS queries for the office and must keep doing so.",
	"postfix":    "Outbound mail is relayed through Postfix on this machine; mail delivery must not be interrupted.",
	"cups":       "The front-office printers are shared from this machine through CUPS, which must keep running.",
}

func servicePretty(s string) string {
	names := map[string]string{"ssh": "OpenSSH server (sshd)", "vsftpd": "FTP server (vsftpd)", "apache2": "Apache web server",
		"nginx": "nginx web server", "samba": "Samba file sharing (smbd)", "mysql": "MySQL/MariaDB database server", "mariadb": "MariaDB database server",
		"x2goserver": "X2Go server", "rdp": "Remote Desktop Services", "iis": "IIS web server (World Wide Web Publishing)", "ftp": "FTP service",
		"smb": "File and printer sharing (Server service)", "dns": "DNS server", "ad": "Active Directory Domain Services", "bind9": "DNS server (BIND)", "postfix": "Postfix mail server", "cups": "CUPS print server"}
	if n, ok := names[strings.ToLower(s)]; ok {
		return n
	}
	return s
}

var osPretty = map[string]string{"ubuntu": "Ubuntu", "mint": "Linux Mint", "debian": "Debian", "windows": "Windows", "windows-server": "Windows Server", "freebsd": "FreeBSD"}

// Model is the README content before rendering.
type Model struct {
	Title, Company, OS string
	Story              []string // paragraphs
	Rules              []string
	You, YouPassword   string
	Admins             []check.Account
	Users              []string
	Services           []string // explicit list (may be empty when hidden in prose)
	Software           []string
	Tools              []string
	Tasks              []string
	Notes              []string
	Forensics          int
}

var storyOpeners = []string{
	"%s has grown quickly and its IT has not kept up. Last week an outside auditor reported that this %s machine no longer meets company security policy, and the previous administrator has left the company.",
	"%s recently took over this %s machine from a contractor. Nobody is sure what was changed on it, and the security team has asked for it to be brought back in line with company policy.",
	"After a phishing incident at %s, management ordered a review of every server and workstation. This %s machine is next on the list and you have been assigned to secure it.",
}

// Readme builds the README model.
func Readme(r *scenario.Resolved) *Model {
	sc := r.Scenario
	rs := r.Source.Stream("readme")
	company := sc.Story.Company
	if company == "" {
		company = sc.Name
	}
	osName := osPretty[sc.Target.OS]
	if len(sc.Target.Versions) > 0 {
		osName += " " + sc.Target.Versions[0]
	}
	m := &Model{Title: sc.Name, Company: company, OS: osName, You: sc.You.Name, YouPassword: sc.You.Password, Admins: sc.Users.Admins, Users: sc.Users.Standard}
	hard, easy := sc.Difficulty == "hard", sc.Difficulty == "" || sc.Difficulty == "easy"

	if t := strings.TrimSpace(sc.Story.Text); t != "" {
		for _, p := range strings.Split(t, "\n\n") {
			m.Story = append(m.Story, strings.Join(strings.Fields(p), " "))
		}
	} else {
		m.Story = append(m.Story, fmt.Sprintf(rng.Pick(rs, storyOpeners), company, osName))
	}

	// Requirements woven into the prose: critical services, routing, business
	// data, plus whatever sentences individual checks contribute.
	var prose []string
	if sc.Domain != "" {
		prose = append(prose, fmt.Sprintf("The Active Directory domain is %s. User accounts are domain accounts: manage them in Active Directory Users and Computers.", strings.ToLower(sc.Domain)))
	}
	for _, s := range sc.Services.Critical {
		if p, ok := servicePhrase[strings.ToLower(s)]; ok {
			prose = append(prose, p)
		} else {
			prose = append(prose, fmt.Sprintf("The %s service is part of daily operations and must keep running.", s))
		}
	}
	if sc.RoutesTraffic {
		prose = append(prose, "This machine also forwards traffic between two office networks, so it must continue to route packets.")
	}
	for _, d := range sc.BusinessDirs {
		prose = append(prose, fmt.Sprintf("Everything under %s is business data, including any audio and video files, and must not be deleted.", d))
	}
	its := items(r)
	for _, it := range its {
		if it.desc.Prose != "" {
			prose = append(prose, it.desc.Prose)
		}
		if it.desc.Task != "" {
			m.Tasks = append(m.Tasks, it.desc.Task)
		}
		if it.desc.Question != "" {
			m.Forensics++
		}
	}
	if !easy && (len(sc.Software.Required) > 0 || len(sc.Software.AuthorizedTools) > 0) {
		if len(sc.Software.Required) > 0 {
			prose = append(prose, fmt.Sprintf("Employees need %s to do their jobs; this software must stay installed.", list(sc.Software.Required)))
		}
		if len(sc.Software.AuthorizedTools) > 0 {
			prose = append(prose, fmt.Sprintf("The security team is allowed to keep %s on this machine for authorized testing.", list(sc.Software.AuthorizedTools)))
		}
	} else {
		m.Software, m.Tools = sc.Software.Required, sc.Software.AuthorizedTools
	}
	if hard && len(m.Tasks) > 0 {
		prose = append(prose, "Management has also asked for the following: "+strings.Join(m.Tasks, " "))
		m.Tasks = nil
	}
	if len(prose) > 0 {
		m.Story = append(m.Story, strings.Join(prose, " "))
	}
	if !hard {
		for _, s := range sc.Services.Critical {
			m.Services = append(m.Services, servicePretty(s))
		}
	}

	fw := map[string]string{"ufw": "UFW (Uncomplicated Firewall)", "nftables": "nftables", "firewalld": "firewalld", "iptables": "iptables",
		"windows": "Windows Defender Firewall", "pf": "pf (the OpenBSD packet filter)", "ipfw": "ipfw", "none": ""}[r.Facts.Firewall]
	if fw != "" {
		m.Notes = append(m.Notes, "Company policy is to use "+fw+" as the host firewall on this machine. Do not replace it with a different firewall.")
	}
	m.Rules = []string{
		"Read this entire README before you change anything. Requirements are stated in the text as well as in the lists.",
		"Do not stop, remove or interfere with the Bluefire scoring engine. Interference is recorded and may cost points.",
		fmt.Sprintf("You are logged in as %s. Do not change that account's password, lock it, or remove its administrator rights.", sc.You.Name),
		"Only the people listed below may have accounts, and only the listed administrators may have administrator rights.",
		"All accounts other than your own should have strong passwords. Authorized administrators must be able to keep working.",
		"Company policy forbids non-work media files, games, and hacking or password-cracking tools unless this README says otherwise.",
		"Keep the operating system and applications the company depends on working. Breaking a required service costs points.",
	}
	port := sc.Engine.ReportPort
	if port <= 0 {
		port = 8640
	}
	m.Rules = append(m.Rules, fmt.Sprintf("When you are finished, you can see what you missed at http://127.0.0.1:%d/review. Opening the answers ends the round for good: your score is frozen and nothing you change afterwards counts.", port))
	if m.Forensics > 0 {
		m.Rules = append([]string{fmt.Sprintf("There %s on your desktop. Answer %s first: securing the system can destroy the evidence you need.",
			plural(m.Forensics, "is 1 Forensics Question file", fmt.Sprintf("are %d Forensics Question files", m.Forensics)), plural(m.Forensics, "it", "them"))}, m.Rules...)
	}
	return m
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

func list(xs []string) string {
	switch len(xs) {
	case 0:
		return ""
	case 1:
		return xs[0]
	case 2:
		return xs[0] + " and " + xs[1]
	}
	return strings.Join(xs[:len(xs)-1], ", ") + ", and " + xs[len(xs)-1]
}

// ReadmeMarkdown renders the README as Markdown.
func ReadmeMarkdown(r *scenario.Resolved) string {
	m := Readme(r)
	var b strings.Builder
	fmt.Fprintf(&b, "# %s — README\n\n**%s · %s practice image**\n\n", m.Title, m.Company, m.OS)
	b.WriteString("## Before you start\n\n")
	for _, x := range m.Rules {
		b.WriteString("- " + x + "\n")
	}
	b.WriteString("\n## Scenario\n\n" + strings.Join(m.Story, "\n\n") + "\n\n")
	for _, n := range m.Notes {
		b.WriteString(n + "\n\n")
	}
	if len(m.Tasks) > 0 {
		b.WriteString("## Tasks from management\n\n")
		for i, t := range m.Tasks {
			fmt.Fprintf(&b, "%d. %s\n", i+1, t)
		}
		b.WriteString("\n")
	}
	b.WriteString("## Authorized administrators\n\n")
	if m.YouPassword != "" {
		fmt.Fprintf(&b, "- %s (you) — password: `%s`\n", m.You, m.YouPassword)
	} else {
		fmt.Fprintf(&b, "- %s (you)\n", m.You)
	}
	for _, a := range m.Admins {
		if a.Password != "" {
			fmt.Fprintf(&b, "- %s — password: `%s`\n", a.Name, a.Password)
		} else {
			fmt.Fprintf(&b, "- %s\n", a.Name)
		}
	}
	b.WriteString("\n## Authorized users\n\n")
	if len(m.Users) == 0 {
		b.WriteString("- (none besides the administrators)\n")
	}
	for _, u := range m.Users {
		b.WriteString("- " + u + "\n")
	}
	section := func(title string, xs []string) {
		if len(xs) > 0 {
			b.WriteString("\n## " + title + "\n\n")
			for _, x := range xs {
				b.WriteString("- " + x + "\n")
			}
		}
	}
	section("Critical services", m.Services)
	section("Required software", m.Software)
	section("Authorized security tools", m.Tools)
	b.WriteString("\n---\nBluefire practice image. Not affiliated with any competition.\n")
	return b.String()
}

const css = `:root{--bg:#f4f6fb;--card:#fff;--ink:#14213d;--mute:#5b6781;--line:#dfe4ee;--accent:#1f5eff}
@media (prefers-color-scheme:dark){:root{--bg:#0d1424;--card:#151e33;--ink:#e8edf8;--mute:#9aa7c2;--line:#26324d;--accent:#7aa2ff}}
body{margin:0;background:var(--bg);color:var(--ink);font:17px/1.6 Georgia,"Times New Roman",serif}
main{max-width:780px;margin:0 auto;padding:28px 18px 60px}
h1{font:700 1.7rem/1.2 system-ui,sans-serif;margin:0 0 4px;border-bottom:3px solid var(--accent);padding-bottom:10px}
h2{font:700 .95rem system-ui,sans-serif;text-transform:uppercase;letter-spacing:.08em;color:var(--mute);margin:30px 0 8px}
.sub{font:.95rem system-ui,sans-serif;color:var(--mute)}
section,.box{background:var(--card);border:1px solid var(--line);border-radius:10px;padding:6px 20px;margin-top:8px}
code{font:.92em ui-monospace,Consolas,monospace;background:var(--bg);padding:1px 5px;border-radius:4px}
li{margin:5px 0}table{border-collapse:collapse;width:100%;font:.9rem system-ui,sans-serif;background:var(--card)}
td,th{border:1px solid var(--line);padding:7px 9px;text-align:left;vertical-align:top}th{background:var(--bg)}
.pen{color:#b3261e}.inert{font-size:.85em;color:var(--mute)}footer{margin-top:30px;font:.85rem system-ui,sans-serif;color:var(--mute)}`

func e(s string) string { return html.EscapeString(s) }

// ReadmeHTML renders the README as a self-contained HTML page.
func ReadmeHTML(r *scenario.Resolved) string {
	m := Readme(r)
	var b strings.Builder
	fmt.Fprintf(&b, "<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\"><meta name=\"viewport\" content=\"width=device-width,initial-scale=1\"><title>%s README</title><style>%s</style></head><body><main>", e(m.Title), css)
	fmt.Fprintf(&b, "<h1>%s — README</h1><div class=\"sub\">%s · %s practice image</div>", e(m.Title), e(m.Company), e(m.OS))
	ul := func(title string, xs []string, ordered bool) {
		if len(xs) == 0 {
			return
		}
		tag := "ul"
		if ordered {
			tag = "ol"
		}
		fmt.Fprintf(&b, "<h2>%s</h2><section><%s>", e(title), tag)
		for _, x := range xs {
			b.WriteString("<li>" + e(x) + "</li>")
		}
		fmt.Fprintf(&b, "</%s></section>", tag)
	}
	ul("Before you start", m.Rules, false)
	b.WriteString("<h2>Scenario</h2><section>")
	for _, p := range append(append([]string{}, m.Story...), m.Notes...) {
		b.WriteString("<p>" + e(p) + "</p>")
	}
	b.WriteString("</section>")
	ul("Tasks from management", m.Tasks, true)
	b.WriteString("<h2>Authorized administrators</h2><section><ul>")
	if m.YouPassword != "" {
		fmt.Fprintf(&b, "<li><strong>%s</strong> (you) — password: <code>%s</code></li>", e(m.You), e(m.YouPassword))
	} else {
		fmt.Fprintf(&b, "<li><strong>%s</strong> (you)</li>", e(m.You))
	}
	for _, a := range m.Admins {
		if a.Password != "" {
			fmt.Fprintf(&b, "<li><strong>%s</strong> — password: <code>%s</code></li>", e(a.Name), e(a.Password))
		} else {
			fmt.Fprintf(&b, "<li><strong>%s</strong></li>", e(a.Name))
		}
	}
	b.WriteString("</ul></section>")
	us := m.Users
	if len(us) == 0 {
		us = []string{"(none besides the administrators)"}
	}
	ul("Authorized users", us, false)
	ul("Critical services", m.Services, false)
	ul("Required software", m.Software, false)
	ul("Authorized security tools", m.Tools, false)
	b.WriteString("<footer>Bluefire practice image. Not affiliated with any competition.</footer></main></body></html>\n")
	return b.String()
}

// AnswerKeyMarkdown renders the coach's answer key.
func AnswerKeyMarkdown(r *scenario.Resolved) string {
	var b strings.Builder
	sc := r.Scenario
	fmt.Fprintf(&b, "# Answer key — %s\n\n", sc.Name)
	fmt.Fprintf(&b, "- Scenario: `%s` · target: %s · difficulty: %s\n- Seed: `%d` (the same scenario and seed always produce this exact key)\n- Maximum score: **%d** points\n\n",
		sc.ID, osPretty[sc.Target.OS], orDash(sc.Difficulty), r.Seed, r.MaxPoints())
	b.WriteString("> Keep this file off the image. Anything marked INERT is a harmless stand-in planted for training and is removed by `bluefire revert`.\n\n")
	its := items(r)
	if len(r.Vars) > 1 {
		b.WriteString("## Values chosen by the seed\n\n")
		var ks []string
		for k := range r.Vars {
			if k != "you" {
				ks = append(ks, k)
			}
		}
		sort.Strings(ks)
		for _, k := range ks {
			fmt.Fprintf(&b, "- `%s` = `%s`\n", k, r.Vars[k])
		}
		b.WriteString("\n")
	}
	groups := map[string]scenario.Group{}
	for _, g := range r.Groups {
		groups[g.ID] = g
	}
	write := func(title string, pick func(item) bool) {
		n := 0
		for _, it := range its {
			if !pick(it) {
				continue
			}
			if n == 0 {
				b.WriteString("## " + title + "\n\n")
			}
			n++
			pts := fmt.Sprintf("%+d pts", it.def.Points)
			if it.def.Group != "" {
				g := groups[it.def.Group]
				pts = fmt.Sprintf("part of group `%s` (%d pts, %s)", g.ID, g.Points, g.Mode)
			}
			fmt.Fprintf(&b, "### %d. %s — %s\n\n", n, it.desc.Title, pts)
			fmt.Fprintf(&b, "- Check: `%s` (`%s`, %s)\n", it.def.ID, it.def.Type, it.cat)
			if it.desc.Question != "" {
				fmt.Fprintf(&b, "- Question: %s\n- Accepted answers: %s\n", it.desc.Question, codeList(it.desc.Answers))
			}
			fmt.Fprintf(&b, "- How to fix: %s\n", it.desc.Fix)
			fmt.Fprintf(&b, "- Planted by the build: %s\n", strings.Join(it.desc.Changes, "; "))
			if it.desc.Inert != "" {
				fmt.Fprintf(&b, "- **INERT TRAINING ARTIFACT:** %s\n", it.desc.Inert)
			}
			if len(it.def.Requires) > 0 {
				fmt.Fprintf(&b, "- Only scores after: %s\n", codeList(it.def.Requires))
			}
			if len(it.def.After) > 0 {
				fmt.Fprintf(&b, "- Should be done after: %s", codeList(it.def.After))
				if it.def.EarlyPenalty > 0 {
					fmt.Fprintf(&b, " (doing it first costs %d pts once)", it.def.EarlyPenalty)
				}
				b.WriteString("\n")
			}
			if it.def.Hint != "" {
				fmt.Fprintf(&b, "- Note: %s\n", it.def.Hint)
			}
			if it.def.Auto {
				b.WriteString("- Generated automatically from the README facts.\n")
			}
			b.WriteString("\n")
		}
	}
	write("Forensics questions", func(it item) bool { return it.desc.Question != "" })
	write("Scored vulnerabilities", func(it item) bool { return !it.penalty && it.desc.Question == "" })
	write("Penalties (things that must not be broken)", func(it item) bool { return it.penalty })
	if e := r.Scenario.Engine; e.StopPenalty > 0 {
		fmt.Fprintf(&b, "## Engine\n\n- Stopping the scoring engine costs %d pts each time it is detected.\n", e.StopPenalty)
	}
	return b.String()
}

func orDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

func codeList(xs []string) string {
	var out []string
	for _, x := range xs {
		out = append(out, "`"+x+"`")
	}
	return strings.Join(out, ", ")
}

// AnswerKeyHTML renders the answer key as a self-contained HTML page.
func AnswerKeyHTML(r *scenario.Resolved) string {
	return "<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\"><meta name=\"viewport\" content=\"width=device-width,initial-scale=1\"><title>Answer key</title><style>" +
		css + "</style></head><body><main>" + mdToHTML(AnswerKeyMarkdown(r)) + "</main></body></html>\n"
}

// mdToHTML converts the small Markdown subset the generators emit.
func mdToHTML(md string) string {
	var b strings.Builder
	inList := false
	closeList := func() {
		if inList {
			b.WriteString("</ul>")
			inList = false
		}
	}
	for _, line := range strings.Split(md, "\n") {
		switch {
		case strings.HasPrefix(line, "### "):
			closeList()
			b.WriteString("<h3>" + inline(line[4:]) + "</h3>")
		case strings.HasPrefix(line, "## "):
			closeList()
			b.WriteString("<h2>" + inline(line[3:]) + "</h2>")
		case strings.HasPrefix(line, "# "):
			closeList()
			b.WriteString("<h1>" + inline(line[2:]) + "</h1>")
		case strings.HasPrefix(line, "- "):
			if !inList {
				b.WriteString("<ul>")
				inList = true
			}
			b.WriteString("<li>" + inline(line[2:]) + "</li>")
		case strings.HasPrefix(line, "> "):
			closeList()
			b.WriteString("<div class=\"box\"><p>" + inline(line[2:]) + "</p></div>")
		case strings.TrimSpace(line) == "":
			closeList()
		default:
			closeList()
			b.WriteString("<p>" + inline(line) + "</p>")
		}
	}
	closeList()
	return b.String()
}

func inline(s string) string {
	s = e(s)
	for _, d := range []struct{ mark, open, close string }{{"**", "<strong>", "</strong>"}, {"`", "<code>", "</code>"}} {
		parts := strings.Split(s, d.mark)
		if len(parts)%2 == 0 {
			continue // unbalanced: leave as is
		}
		var o strings.Builder
		for i, p := range parts {
			if i%2 == 1 {
				o.WriteString(d.open + p + d.close)
			} else {
				o.WriteString(p)
			}
		}
		s = o.String()
	}
	return s
}
