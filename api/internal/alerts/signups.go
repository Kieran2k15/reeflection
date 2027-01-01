package alerts

// Alerts for the site's owner, sent to an SNS topic with an email subscription.

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sns"

	"github.com/Kieran2k15/reeflection/internal/auth"
)

// How long an alert can take to send before giving up
const publishTimeout = 10 * time.Second

// SNS only takes an ASCII subject under 100 characters, so the person's name goes in the message
const signUpSubject = "New REEFlection user"

// The part of the SNS client used here, so tests can fake it
type publisher interface {
	Publish(ctx context.Context, params *sns.PublishInput, optFns ...func(*sns.Options)) (*sns.PublishOutput, error)
}

// Sends an alert when someone signs up
type SignUps struct {
	client   publisher
	topicARN string
}

func NewSignUps(client publisher, topicARN string) *SignUps {
	return &SignUps{client: client, topicARN: topicARN}
}

// Alerts about a new user, in the background: a slow or failing alert never holds up or breaks their sign-in
func (s *SignUps) NewUser(u auth.User, provider string) {
	go s.send(u, provider)
}

func (s *SignUps) send(u auth.User, provider string) {

	ctx, cancel := context.WithTimeout(context.Background(), publishTimeout)
	defer cancel()

	// Google leaves the email out when it hasn't verified it
	email := u.Email
	if email == "" {
		email = "(none)"
	}

	message := fmt.Sprintf("Name: %s\nEmail: %s\nSigned in with: %s\nUser ID: %s\n", u.Name, email, provider, u.RktubeID)

	_, err := s.client.Publish(ctx, &sns.PublishInput{
		TopicArn: aws.String(s.topicARN),
		Subject:  aws.String(signUpSubject),
		Message:  aws.String(message),
	})
	if err != nil {
		log.Printf("ERROR alerts sign-up alert for %s failed: %v", u.RktubeID, err)
		return
	}

	log.Printf("INFO alerts sign-up alert sent for %s", u.RktubeID)
}
