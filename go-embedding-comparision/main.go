package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type idea struct {
	url     string
	content string
	author  string
}

func main() {

	// Get the Discord & openAI keys, channelIDs, etc
	if err := godotenv.Load(); err != nil {
		log.Fatal("failed to read .env file: %w", err)
	}

	DISCORD_CHANNEL_ID := os.Getenv("DISCORD_CHANNEL_ID")
	IDEA_URL := os.Getenv("IDEA_URL")

	taskIdeas := fetchAllIdeas(DISCORD_CHANNEL_ID)

	// Out of these, we want to compare all the tasks with the idea_url = IDEA_URL task.
	// for that we need to first separate it out
	var focusIdea idea
	remainingIdeas := make([]idea, len(taskIdeas)-1, len(taskIdeas)-1)
	for _, taskidea := range taskIdeas {
		if taskidea.url == IDEA_URL {
			focusIdea = taskidea
		} else {
			remainingIdeas = append(remainingIdeas, taskidea)
		}
	}

	// Now we have our focus idea and the list of remainingIdeas, all we need now is to get the vector embeddings of these ideas using openai model

}
