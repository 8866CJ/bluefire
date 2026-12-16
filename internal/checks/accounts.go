package checks

import (
	"bluefire/internal/check"
	"bluefire/internal/host"
)

func init() {
	check.Register(&check.Type{
		Name: "user.unauthorized", Category: "Accounts", OS: allOS,
		Summary: "An account that is not on the README's list exists; scored when it is removed.",
		Params:  []check.Param{str("user", "Account name to plant.", true)},
		Validate: func(p P, f *Facts) []string {
			if f.IsAuthorized(p.Str("user")) {
				return []string{"user " + p.Str("user") + " is listed as authorized in this scenario, so it cannot also be an unauthorized user"}
			}
			return nil
		},
		New: func(p P, f *Facts) check.Module { return &userUnauth{p.Str("user")} },
		Fixtures: []check.Fixture{{Name: "basic", Params: P{"user": "mallory"},
			Fix: func(h host.Host) error { return h.UserDel("mallory") }}},
	})
	check.Register(&check.Type{
		Name: "user.authorized", Category: "Accounts", OS: allOS, Penalty: true,
		Summary: "An authorized account must keep existing; penalty if it is deleted.",
		Params:  []check.Param{str("user", "Authorized account name.", true)},
		New:     func(p P, f *Facts) check.Module { return &userAuth{p.Str("user")} },
		Fixtures: []check.Fixture{{Name: "basic", Params: P{"user": "quill"},
			Facts: &Facts{OS: "", You: "kestrel", Users: []string{"quill"}},
			Break: func(h host.Host) error { return h.UserDel("quill") }}},
	})
	check.Register(&check.Type{
		Name: "admin.unauthorized", Category: "Accounts", OS: allOS,
		Summary: "A user who should be a standard user has administrator rights; scored when they are removed from the admin group.",
		Params:  []check.Param{str("user", "Account that wrongly has admin rights.", true)},
		Validate: func(p P, f *Facts) []string {
			if f.IsAdmin(p.Str("user")) {
				return []string{"user " + p.Str("user") + " is an authorized administrator in this scenario"}
			}
			return nil
		},
		New: func(p P, f *Facts) check.Module { return &adminUnauth{p.Str("user")} },
		Fixtures: []check.Fixture{{Name: "basic", Params: P{"user": "mina"},
			Fix: func(h host.Host) error { return h.GroupDelMember(host.AdminGroup(h), "mina") }}},
	})
	check.Register(&check.Type{
		Name: "admin.authorized", Category: "Accounts", OS: allOS, Penalty: true,
		Summary: "An authorized administrator must keep admin rights; penalty if demoted or deleted.",
		Params:  []check.Param{str("user", "Authorized administrator.", true)},
		New:     func(p P, f *Facts) check.Module { return &adminAuth{p.Str("user")} },
		Fixtures: []check.Fixture{{Name: "basic", Params: P{"user": "orla"},
			Break:   func(h host.Host) error { return h.GroupDelMember(host.AdminGroup(h), "orla") },
			Restore: func(h host.Host) error { return h.GroupAddMember(host.AdminGroup(h), "orla") }}},
	})
}

type userUnauth struct{ user string }

func (m *userUnauth) Describe() Desc {
	return Desc{Title: "Removed unauthorized user " + m.user,
		Fix:     "Delete the account (Linux: `sudo deluser --remove-home " + m.user + "`; FreeBSD: `sudo pw userdel " + m.user + " -r`; Windows: `net user " + m.user + " /delete`). It is not on the README's list of authorized users.",
		Changes: []string{"create user " + m.user}, Dedupe: "account:" + m.user}
}
func (m *userUnauth) Inject(c *Ctx) error { return ensureUser(c, m.user) }
func (m *userUnauth) Check(c *Ctx) (check.State, string) {
	if st, e, bad := hostErr(c); bad {
		return st, e
	}
	if u, ok := host.FindUser(c.Host, m.user); ok {
		return check.Fail, ev("user %s still exists (uid %d)", m.user, u.UID)
	}
	return check.Pass, ev("user %s no longer exists", m.user)
}
func (m *userUnauth) Revert(c *Ctx) error { return dropCreatedUser(c) }

type userAuth struct{ user string }

func (m *userAuth) Describe() Desc {
	return Desc{Title: "Authorized user " + m.user + " was removed",
		Fix:     "Do not delete accounts that the README lists as authorized. Recreate " + m.user + " to clear the penalty.",
		Changes: []string{"ensure user " + m.user + " exists"}, Dedupe: "account-keep:" + m.user}
}
func (m *userAuth) Inject(c *Ctx) error { return ensureUser(c, m.user) }
func (m *userAuth) Check(c *Ctx) (check.State, string) {
	if st, e, bad := hostErr(c); bad {
		return st, e
	}
	if _, ok := host.FindUser(c.Host, m.user); ok {
		return check.Pass, ev("user %s exists", m.user)
	}
	return check.Fail, ev("user %s does not exist", m.user)
}
func (m *userAuth) Revert(c *Ctx) error { return dropCreatedUser(c) }

type adminUnauth struct{ user string }

func (m *adminUnauth) Describe() Desc {
	return Desc{Title: "User " + m.user + " is no longer an administrator",
		Fix:     "Remove " + m.user + " from the administrators group (Linux: `sudo gpasswd -d " + m.user + " sudo`; FreeBSD: `sudo pw groupmod wheel -d " + m.user + "`; Windows: `net localgroup Administrators " + m.user + " /delete`). The README lists them as a standard user.",
		Changes: []string{"ensure user " + m.user + " exists", "add " + m.user + " to the administrators group"}, Dedupe: "admin:" + m.user,
		Also: []string{"account:" + m.user}} // deleting the account also clears this
}
func (m *adminUnauth) Inject(c *Ctx) error {
	if err := ensureUser(c, m.user); err != nil {
		return err
	}
	g := host.AdminGroup(c.Host)
	if !host.InGroup(c.Host, g, m.user) {
		c.Stash["added"] = g
		return c.Host.GroupAddMember(g, m.user)
	}
	return nil
}
func (m *adminUnauth) Check(c *Ctx) (check.State, string) {
	if st, e, bad := hostErr(c); bad {
		return st, e
	}
	if host.IsAdmin(c.Host, m.user) {
		return check.Fail, ev("%s is a member of an administrators group", m.user)
	}
	return check.Pass, ev("%s has no administrator group membership", m.user)
}
func (m *adminUnauth) Revert(c *Ctx) error {
	if g := c.Stash["added"]; g != "" {
		if err := c.Host.GroupDelMember(g, m.user); err != nil {
			return err
		}
	}
	return dropCreatedUser(c)
}

type adminAuth struct{ user string }

func (m *adminAuth) Describe() Desc {
	return Desc{Title: "Authorized administrator " + m.user + " lost administrator rights",
		Fix:     "Keep " + m.user + " in the administrators group; the README lists them as an administrator.",
		Changes: []string{"ensure user " + m.user + " exists", "ensure " + m.user + " is an administrator"}, Dedupe: "admin-keep:" + m.user}
}
func (m *adminAuth) Inject(c *Ctx) error {
	if err := ensureUser(c, m.user); err != nil {
		return err
	}
	if !host.IsAdmin(c.Host, m.user) {
		g := host.AdminGroup(c.Host)
		c.Stash["added"] = g
		return c.Host.GroupAddMember(g, m.user)
	}
	return nil
}
func (m *adminAuth) Check(c *Ctx) (check.State, string) {
	if st, e, bad := hostErr(c); bad {
		return st, e
	}
	if host.IsAdmin(c.Host, m.user) {
		return check.Pass, ev("%s is an administrator", m.user)
	}
	return check.Fail, ev("%s is not in an administrators group (or was deleted)", m.user)
}
func (m *adminAuth) Revert(c *Ctx) error {
	if g := c.Stash["added"]; g != "" {
		if err := c.Host.GroupDelMember(g, m.user); err != nil {
			return err
		}
	}
	return dropCreatedUser(c)
}

func init() {
	check.Register(&check.Type{
		Name: "user.you", Category: "Accounts", OS: allOS, Penalty: true,
		Summary: "The (you) account must stay usable: present, enabled and an administrator. Its password is never read or changed.",
		Params:  []check.Param{str("user", "The (you) account.", true)},
		New:     func(p P, f *Facts) check.Module { return &userYou{p.Str("user")} },
		Fixtures: []check.Fixture{{Name: "locked", Params: P{"user": "kestrel"},
			Break:   func(h host.Host) error { return h.UserMod("kestrel", host.UserChange{Disabled: host.Bool(true)}) },
			Restore: func(h host.Host) error { return h.UserMod("kestrel", host.UserChange{Disabled: host.Bool(false)}) }}},
	})
}

type userYou struct{ user string }

func (m *userYou) Describe() Desc {
	return Desc{Title: "Your own account (" + m.user + ") was locked, demoted or removed",
		Fix:     "Do not lock, disable, delete or demote the account you are logged in as.",
		Changes: []string{"ensure account " + m.user + " exists and is an administrator (an existing password is left alone)"}, Dedupe: "you:" + m.user}
}
func (m *userYou) Inject(c *Ctx) error {
	if _, ok := host.FindUser(c.Host, m.user); !ok {
		if err := c.Host.UserAdd(host.UserSpec{Name: m.user, UID: -1}); err != nil {
			return err
		}
		c.Stash["created_user"] = m.user
	}
	if !host.IsAdmin(c.Host, m.user) {
		c.Stash["added"] = host.AdminGroup(c.Host)
		return c.Host.GroupAddMember(c.Stash["added"], m.user)
	}
	return nil
}
func (m *userYou) Check(c *Ctx) (check.State, string) {
	if st, e, bad := hostErr(c); bad {
		return st, e
	}
	u, ok := host.FindUser(c.Host, m.user)
	switch {
	case !ok:
		return check.Fail, ev("account %s does not exist", m.user)
	case u.Disabled:
		return check.Fail, ev("account %s is locked or disabled", m.user)
	case !host.IsAdmin(c.Host, m.user):
		return check.Fail, ev("account %s is no longer an administrator", m.user)
	}
	return check.Pass, ev("account %s is present, enabled and an administrator", m.user)
}
func (m *userYou) Revert(c *Ctx) error {
	if g := c.Stash["added"]; g != "" {
		c.Host.GroupDelMember(g, m.user)
	}
	return dropCreatedUser(c)
}
