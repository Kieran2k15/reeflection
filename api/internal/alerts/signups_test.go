package alerts

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sns"

	"github.com/Kieran2k15/reeflection/internal/auth"
)

// Records what would be published. Waits for release first when it's set, and answers with err
type fakePublisher struct {
	release chan struct{}
	sent    chan *sns.PublishInput
	err     error
}

func (f *fakePublisher) Publish(ctx context.Context, params *sns.PublishInput, optFns ...func(*sns.Options)) (*sns.PublishOutput, error) {
	if f.release != nil {
		<-f.release
	}
	f.sent <- params
	return &sns.PublishOutput{}, f.err
}

var diver = auth.User{RktubeID: "user-1", Email: "diver@example.com", Name: "Zoë Diver"}

// The alert goes to the topic, with the person in the message and a plain ASCII subject (SNS rejects anything else)
func TestSignUpAlert(t *testing.T) {

	f := &fakePublisher{sent: make(chan *sns.PublishInput, 1)}
	NewSignUps(f, "arn:aws:sns:us-west-2:123456789012:reeflection-signups").send(diver, "google")

	in := <-f.sent
	if got := aws.ToString(in.TopicArn); got != "arn:aws:sns:us-west-2:123456789012:reeflection-signups" {
		t.Errorf("topic %q", got)
	}
	if got := aws.ToString(in.Subject); got != "New REEFlection user" {
		t.Errorf("subject %q", got)
	}
	for _, want := range []string{"Zoë Diver", "diver@example.com", "google", "user-1"} {
		if !strings.Contains(aws.ToString(in.Message), want) {
			t.Errorf("message %q doesn't have %q", aws.ToString(in.Message), want)
		}
	}
}

// An unverified Google email arrives empty, and the message says so rather than leaving a blank
func TestSignUpAlertWithoutEmail(t *testing.T) {

	f := &fakePublisher{sent: make(chan *sns.PublishInput, 1)}
	NewSignUps(f, "topic").send(auth.User{RktubeID: "user-2", Name: "No Email"}, "google")

	if msg := aws.ToString((<-f.sent).Message); !strings.Contains(msg, "Email: (none)") {
		t.Errorf("message %q", msg)
	}
}

// NewUser doesn't wait for SNS: sign-in carries on while the alert is still sending
func TestNewUserDoesNotWait(t *testing.T) {

	f := &fakePublisher{release: make(chan struct{}), sent: make(chan *sns.PublishInput, 1)}

	returned := make(chan struct{})
	go func() {
		NewSignUps(f, "topic").NewUser(diver, "google")
		close(returned)
	}()

	select {
	case <-returned:
	case <-time.After(time.Second):
		t.Fatal("NewUser waited for the publish")
	}

	// The alert is still sent once SNS answers
	close(f.release)
	select {
	case <-f.sent:
	case <-time.After(time.Second):
		t.Fatal("alert never sent")
	}
}

// A failed publish is only logged
func TestSignUpAlertFailure(t *testing.T) {
	f := &fakePublisher{sent: make(chan *sns.PublishInput, 1), err: errors.New("AuthorizationError")}
	NewSignUps(f, "topic").send(diver, "google")
	<-f.sent
}
