package apprelease_test

import (
	"testing"

	"github.com/infraboard/shipdeck/server/mdeploy/apprelease"
)

func TestVisibleInMineInbox(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		in   apprelease.MineVisibilityInput
		want bool
	}{
		{
			name: "no role",
			in: apprelease.MineVisibilityInput{
				TicketStatus:    apprelease.APPROVAL_TICKET_PENDING,
				HasApproverRole: false,
			},
			want: false,
		},
		{
			name: "approver pending",
			in: apprelease.MineVisibilityInput{
				TicketStatus:    apprelease.APPROVAL_TICKET_PENDING,
				HasApproverRole: true,
				Operator:        "bob",
				ReleaseCreator:  "alice",
				ForbidSelf:      true,
			},
			want: true,
		},
		{
			name: "creator blocked by forbid self",
			in: apprelease.MineVisibilityInput{
				TicketStatus:    apprelease.APPROVAL_TICKET_PENDING,
				HasApproverRole: true,
				Operator:        "alice",
				ReleaseCreator:  "alice",
				ForbidSelf:      true,
			},
			want: false,
		},
		{
			name: "creator admin bypass",
			in: apprelease.MineVisibilityInput{
				TicketStatus:    apprelease.APPROVAL_TICKET_PENDING,
				HasApproverRole: true,
				Operator:        "alice",
				ReleaseCreator:  "alice",
				ForbidSelf:      true,
				AdminBypass:     true,
			},
			want: true,
		},
		{
			name: "history keeps creator even with forbid self",
			in: apprelease.MineVisibilityInput{
				TicketStatus:    apprelease.APPROVAL_TICKET_APPROVED,
				HasApproverRole: true,
				Operator:        "alice",
				ReleaseCreator:  "alice",
				ForbidSelf:      true,
			},
			want: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := apprelease.VisibleInMineInbox(tc.in); got != tc.want {
				t.Fatalf("VisibleInMineInbox()=%v want %v", got, tc.want)
			}
		})
	}
}

func TestPaginateItems(t *testing.T) {
	t.Parallel()
	items := []int{1, 2, 3, 4, 5}
	total, page := apprelease.PaginateItems(items, 2, 2)
	if total != 5 {
		t.Fatalf("total=%d", total)
	}
	if len(page) != 2 || page[0] != 3 || page[1] != 4 {
		t.Fatalf("page=%v", page)
	}
	_, empty := apprelease.PaginateItems(items, 9, 2)
	if len(empty) != 0 {
		t.Fatalf("want empty, got %v", empty)
	}
}
