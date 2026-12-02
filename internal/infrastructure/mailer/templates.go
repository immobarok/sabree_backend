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

func RenderPasswordResetEmail(fullName, resetLink string) string {
	return fmt.Sprintf(
		`<p>Hi %s,</p><p>We received a request to reset your <strong>SABRE</strong> password.</p><p><a href="%s">Click here to reset your password</a></p><p>This link expires in 1 hour. If you did not request this, you can safely ignore this email.</p>`,
		html.EscapeString(fullName),
		html.EscapeString(resetLink),
	)
}
