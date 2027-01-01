package main

import (
	"github.com/antonybholmes/go-jobs"
)

type (
	EmailRoutes struct {
		emailQueue jobs.MailQueue
	}
)

// If user sends a signed access token, they should
// receive a test email at their registered email address.
// func (s *EmailRoutes) TestRoute(c *gin.Context) {
// 	user, err := userjwt.GetJWTUser(c)

// 	if err != nil {
// 		c.Error(err)
// 		return
// 	}

// 	ctx := c.Request.Context()

// 	userId, err := uuid.Parse(user.Subject)
// 	if err != nil {
// 		c.Error(err)
// 		return
// 	}

// 	mailItem := email.NewTestMailItem(userId, user.Email)

// 	if err := s.emailQueue.SendMail(ctx, mailItem); err != nil {
// 		env.Debug().Err(err).Msgf("Failed to send test email to %s", user.Email)
// 		web.UnauthorizedResp(c, fmt.Errorf("send email for user %s: %w", user.Subject, err))
// 		return
// 	}

// }
