package loan

import "example.com/x/member"

func Owner(m member.Member) string {
	return m.ID
}
