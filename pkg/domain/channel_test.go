package domain_test

import (
	"testing"

	"github.com/abhipray-cpu/hashigo/pkg/domain"
)

func TestChannel_String(t *testing.T) {
	tests := []struct {
		name    string
		channel domain.Channel
		want    string
	}{
		{"Email channel", domain.ChannelEmail, "email"},
		{"SMS channel", domain.ChannelSMS, "sms"},
		{"Push channel", domain.ChannelPush, "push"},
		{"Voice channel", domain.ChannelVoice, "voice"},
		{"InApp channel", domain.ChannelInApp, "in_app"},
		{"WhatsApp channel", domain.ChannelWhatsApp, "whatsapp"},
		{"Telegram channel", domain.ChannelTelegram, "telegram"},
		{"Slack channel", domain.ChannelSlack, "slack"},
		{"Teams channel", domain.ChannelTeams, "teams"},
		{"Discord channel", domain.ChannelDiscord, "discord"},
		{"Webhook channel", domain.ChannelWebhook, "webhook"},
		{"Unknown channel", domain.Channel(99), "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.channel.String(); got != tt.want {
				t.Errorf("Channel.String() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestChannel_IsValid(t *testing.T) {
	tests := []struct {
		name    string
		channel domain.Channel
		want    bool
	}{
		{"Email is valid", domain.ChannelEmail, true},
		{"SMS is valid", domain.ChannelSMS, true},
		{"Push is valid", domain.ChannelPush, true},
		{"Voice is valid", domain.ChannelVoice, true},
		{"InApp is valid", domain.ChannelInApp, true},
		{"WhatsApp is valid", domain.ChannelWhatsApp, true},
		{"Telegram is valid", domain.ChannelTelegram, true},
		{"Slack is valid", domain.ChannelSlack, true},
		{"Teams is valid", domain.ChannelTeams, true},
		{"Discord is valid", domain.ChannelDiscord, true},
		{"Webhook is valid", domain.ChannelWebhook, true},
		{"Zero is invalid", domain.Channel(0), false},
		{"Negative is invalid", domain.Channel(-1), false},
		{"Out of range is invalid", domain.Channel(99), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.channel.IsValid(); got != tt.want {
				t.Errorf("Channel.IsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParseChannel(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    domain.Channel
		wantErr bool
	}{
		{"Parse email", "email", domain.ChannelEmail, false},
		{"Parse EMAIL", "EMAIL", domain.ChannelEmail, false},
		{"Parse sms", "sms", domain.ChannelSMS, false},
		{"Parse SMS", "SMS", domain.ChannelSMS, false},
		{"Parse push", "push", domain.ChannelPush, false},
		{"Parse PUSH", "PUSH", domain.ChannelPush, false},
		{"Parse voice", "voice", domain.ChannelVoice, false},
		{"Parse VOICE", "VOICE", domain.ChannelVoice, false},
		{"Parse in_app", "in_app", domain.ChannelInApp, false},
		{"Parse IN_APP", "IN_APP", domain.ChannelInApp, false},
		{"Parse in-app with dash", "in-app", domain.ChannelInApp, false},
		{"Parse inapp", "inapp", domain.ChannelInApp, false},
		{"Parse whatsapp", "whatsapp", domain.ChannelWhatsApp, false},
		{"Parse WHATSAPP", "WHATSAPP", domain.ChannelWhatsApp, false},
		{"Parse telegram", "telegram", domain.ChannelTelegram, false},
		{"Parse TELEGRAM", "TELEGRAM", domain.ChannelTelegram, false},
		{"Parse slack", "slack", domain.ChannelSlack, false},
		{"Parse SLACK", "SLACK", domain.ChannelSlack, false},
		{"Parse teams", "teams", domain.ChannelTeams, false},
		{"Parse TEAMS", "TEAMS", domain.ChannelTeams, false},
		{"Parse discord", "discord", domain.ChannelDiscord, false},
		{"Parse DISCORD", "DISCORD", domain.ChannelDiscord, false},
		{"Parse webhook", "webhook", domain.ChannelWebhook, false},
		{"Parse WEBHOOK", "WEBHOOK", domain.ChannelWebhook, false},
		{"Parse empty string", "", domain.Channel(0), true},
		{"Parse invalid", "invalid", domain.Channel(0), true},
		{"Parse unknown", "unknown", domain.Channel(0), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := domain.ParseChannel(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseChannel() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("ParseChannel() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestChannel_MarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		channel domain.Channel
		want    string
	}{
		{"Marshal email", domain.ChannelEmail, `"email"`},
		{"Marshal sms", domain.ChannelSMS, `"sms"`},
		{"Marshal push", domain.ChannelPush, `"push"`},
		{"Marshal voice", domain.ChannelVoice, `"voice"`},
		{"Marshal in_app", domain.ChannelInApp, `"in_app"`},
		{"Marshal whatsapp", domain.ChannelWhatsApp, `"whatsapp"`},
		{"Marshal telegram", domain.ChannelTelegram, `"telegram"`},
		{"Marshal slack", domain.ChannelSlack, `"slack"`},
		{"Marshal teams", domain.ChannelTeams, `"teams"`},
		{"Marshal discord", domain.ChannelDiscord, `"discord"`},
		{"Marshal webhook", domain.ChannelWebhook, `"webhook"`},
		{"Marshal unknown", domain.Channel(99), `"unknown"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.channel.MarshalJSON()
			if err != nil {
				t.Errorf("Channel.MarshalJSON() error = %v", err)
				return
			}
			if string(got) != tt.want {
				t.Errorf("Channel.MarshalJSON() = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestChannel_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name    string
		json    string
		want    domain.Channel
		wantErr bool
	}{
		{"Unmarshal email", `"email"`, domain.ChannelEmail, false},
		{"Unmarshal EMAIL", `"EMAIL"`, domain.ChannelEmail, false},
		{"Unmarshal sms", `"sms"`, domain.ChannelSMS, false},
		{"Unmarshal push", `"push"`, domain.ChannelPush, false},
		{"Unmarshal voice", `"voice"`, domain.ChannelVoice, false},
		{"Unmarshal in_app", `"in_app"`, domain.ChannelInApp, false},
		{"Unmarshal in-app", `"in-app"`, domain.ChannelInApp, false},
		{"Unmarshal whatsapp", `"whatsapp"`, domain.ChannelWhatsApp, false},
		{"Unmarshal telegram", `"telegram"`, domain.ChannelTelegram, false},
		{"Unmarshal slack", `"slack"`, domain.ChannelSlack, false},
		{"Unmarshal teams", `"teams"`, domain.ChannelTeams, false},
		{"Unmarshal discord", `"discord"`, domain.ChannelDiscord, false},
		{"Unmarshal webhook", `"webhook"`, domain.ChannelWebhook, false},
		{"Unmarshal invalid", `"invalid"`, domain.Channel(0), true},
		{"Unmarshal empty", `""`, domain.Channel(0), true},
		{"Unmarshal non-string", `123`, domain.Channel(0), true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c domain.Channel
			err := c.UnmarshalJSON([]byte(tt.json))
			if (err != nil) != tt.wantErr {
				t.Errorf("Channel.UnmarshalJSON() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && c != tt.want {
				t.Errorf("Channel.UnmarshalJSON() = %v, want %v", c, tt.want)
			}
		})
	}
}
