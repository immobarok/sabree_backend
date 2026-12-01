package mailer

import (
	"fmt"
	"html"
)

func RenderInviteEmail(fullName, inviterName, inviteLink string) string {
	return fmt.Sprintf(
		`<p>Hi %s,</p><p>%s invited you to join <strong>SABRE</strong>.</p><p><a href="%s">Click here to set your password and activate your account</a></p><p>This link expires in 48 hours.</p>`,
		html.EscapeString(fullName),
		html.EscapeString(inviterName),
		html.EscapeString(inviteLink),
	)
}
