package review

import (
	"testing"

	"ogs/internal/platform/auth"
	"ogs/internal/user"
)

var (
	stranger      = auth.Identity{UserID: 8, Role: string(user.RoleCustomer)}
	administrator = auth.Identity{UserID: 9, Role: string(user.RoleAdministrator)}
)

func TestOnlyAdministratorsLearnTheRealStatus(t *testing.T) {
	adminAuthor := auth.Identity{UserID: author.UserID, Role: string(user.RoleAdministrator)}
	for _, status := range []Status{StatusPublished, StatusFlagged, StatusHidden} {
		for name, tc := range map[string]struct {
			viewer auth.Identity
			want   string
		}{
			"author":               {author, string(StatusPublished)},
			"administrator":        {administrator, string(status)},
			"administrator author": {adminAuthor, string(status)},
			"stranger":             {stranger, ""},
			"anonymous":            {auth.Identity{}, ""},
		} {
			t.Run(string(status)+" for "+name, func(t *testing.T) {
				got := ""
				if s := toResponse(&Review{UserID: author.UserID, Status: status}, tc.viewer).Status; s != nil {
					got = *s
				}
				if got != tc.want {
					t.Errorf("got status %q, want %q", got, tc.want)
				}
			})
		}
	}
}
