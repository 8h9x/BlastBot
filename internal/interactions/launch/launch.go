package launch

import (
	"context"
	"fmt"
	"time"

	"github.com/8h9x/BlastBot/internal/sessions"
	"github.com/8h9x/fortgo/account"
	"github.com/8h9x/fortgo/auth"
	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/handler"
)

var Definition = discord.SlashCommandCreate{
	Name:        "launch",
	Description: "Produces a windows cmd string to launch fortnite using the current account.",
	Options: []discord.ApplicationCommandOption{
		discord.ApplicationCommandOptionString{
			Name:        "game",
			Description: "The game you wish to launch.",
			Choices: []discord.ApplicationCommandOptionChoiceString{
				{
					Name:  "Fortnite (default)",
					Value: "fn",
				},
				{
					Name:  "Fortnite (ms-store)",
					Value: "fn-ms",
				},
				{
					Name:  "Rocket League",
					Value: "rl",
				},
			},
		},
	},
}

func Handler(event *handler.CommandEvent) error {
	err := event.DeferCreateMessage(true)
	if err != nil {
		return err
	}

	discordId := event.User().ID

	session, err := sessions.GetSessionForUser(discordId)
	if err != nil {
		return fmt.Errorf("unable to get session for user (%s): %s", discordId, err)
	}

	me, err := session.Me(context.Background())
	if err != nil {
		return fmt.Errorf("failed to fetch user info for account (%s): %s", me.ID, err)
	}

	exchange, err := session.Services.Account.GetExchangeCode(
		context.Background(),
		account.NewExchangeCodeConfig().
			WithConsumingClientID(auth.LauncherClient.ID),
	)
	if err != nil {
		return err
	}

	exchangeCredentials, err := session.Services.Account.GetToken(
		context.Background(),
		auth.LauncherClient,
		auth.TokenGrantExchangeCode(exchange.Code),
		auth.TokenTypeEG1,
	)
	if err != nil {
		return err
	}

	launcherExchange, err := session.Services.Account.GetExchangeCode(context.Background(), nil)
	if err != nil {
		return err
	}

	flags := discord.MessageFlagIsComponentsV2
	_, err = event.UpdateInteractionResponse(discord.MessageUpdate{
		Flags: &flags,
		Components: &[]discord.LayoutComponent{
			discord.NewContainer(
				discord.NewTextDisplayf("## Launch Fortnite on Windows as %s", me.DisplayName),
				discord.NewTextDisplay("Paste the following text into a Windows Command Prompt (cmd.exe) and press `Enter`."),
				discord.NewTextDisplayf("```powershell\ncmd /c 'start /d \"%%PROGRAMFILES%%\\Epic Games\\Fortnite\\FortniteGame\\Binaries\\Win64\" FortniteLauncher.exe -AUTH_LOGIN=unused -AUTH_PASSWORD=%s -AUTH_TYPE=exchangecode -epicapp=Fortnite -epicenv=Prod  -EpicPortal -epicsandboxid=fn -epicuserid=%s'\n```", launcherExchange.Code, exchangeCredentials.AccountID),
				discord.NewTextDisplayf("Expires <t:%d:R>", time.Now().Add(5*time.Minute).Unix()),
			),
		},
	})
	return err
}
