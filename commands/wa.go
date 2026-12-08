package commands

import (
	"context"
	"fmt"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"app/services"
)

// WATest sends one message through the configured gateway so the credentials
// and the number can be checked without going through a signup.
type WATest struct{}

func (*WATest) Name() string { return "xorcist:wa" }
func (*WATest) Description() string {
	return "Send a WhatsApp test message to a phone number"
}

func (*WATest) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "NUMBER", Description: "Recipient, local or international form", Required: true},
	}
}

func (w *WATest) Run(ctx context.Context, c *console.Console) error {
	if len(c.Args) == 0 {
		c.Error("No phone number given.")
		return nil
	}

	wa := services.From(ctx).WhatsApp()
	c.Stepf("Provider: %s", wa.Provider())

	number, err := services.NormalizePhone(c.Args[0])
	if err != nil {
		c.Error(err.Error())
		return nil
	}

	text := fmt.Sprintf("XORCIST test message. If you can read this, the gateway works. %s", time.Now().UTC().Format(time.RFC3339))

	if len(c.Args) > 1 {
		text = strings.Join(c.Args[1:], " ")
	}

	if !wa.Enabled() {
		c.Warn("No gateway configured. Set WA_PROVIDER and WA_TOKEN in .env to send for real.")
		c.Stepf("Would send to %s: %s", number, text)
		return nil
	}

	if err := wa.Send(ctx, number, text); err != nil {
		c.Errorf("%v", err)
		return nil
	}

	c.Successf("Sent to %s.", number)
	return nil
}
