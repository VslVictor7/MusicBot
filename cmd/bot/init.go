package main

import (
	"fmt"

	"MusicBot/internal/commands"

	"github.com/bwmarrin/discordgo"
)

func initDiscord(token string) (*discordgo.Session, error) {
	dg, err := discordgo.New("Bot " + token)
	if err != nil {
		return nil, err
	}

	dg.Identify.Intents =
		discordgo.IntentsGuilds |
			discordgo.IntentsGuildMessages |
			discordgo.IntentsMessageContent

	dg.AddHandler(func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		if i.Type != discordgo.InteractionApplicationCommand {
			return
		}
		cmdName := i.ApplicationCommandData().Name
		cmd, ok := commands.RegisteredCommands[cmdName]
		if !ok {
			return
		}
		cmd.Handler(s, i)
	})

	if err := dg.Open(); err != nil {
		return nil, err
	}

	for name, cmd := range commands.RegisteredCommands {
		_, err := dg.ApplicationCommandCreate(dg.State.User.ID, "", cmd.Command())
		if err != nil {
			fmt.Printf("Erro ao registrar /%s: %v\n", name, err)
		}
	}

	return dg, nil
}
