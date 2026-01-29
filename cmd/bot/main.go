package main

import (
	"MusicBot/internal/log"
	"os"
	"os/signal"
	"syscall"

	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	token := os.Getenv("DISCORD_TOKEN")

	dg, err := initDiscord(token)
	if err != nil {
		log.LogError("Falha ao iniciar o bot", err)
		return
	}
	defer dg.Close()

	log.LogInfo("Conectado ao Discord")
	log.LogOk("Bot iniciado com sucesso")

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.LogInfo("Bot Desligando bot...")
}
