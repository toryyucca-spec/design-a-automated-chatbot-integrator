Go
package main

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/gorilla/mux"
	"github.com/slack-go/slack"
)

type Config struct {
	Slack struct {
		Token string `json:"token"`
	} `json:"slack"`
	 Dialogflow struct {
		ProjectID string `json:"project_id"`
		AuthToken string `json:"auth_token"`
	 } `json:"dialogflow"`
}

type Chatbot struct {
	Config Config
	Router *mux.Router
}

func NewChatbot(configFile string) (*Chatbot, error) {
	var config Config
	file, err := os.Open(configFile)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	err = json.NewDecoder(file).Decode(&config)
	if err != nil {
		return nil, err
	}
	router := mux.NewRouter()
	return &Chatbot{config, router}, nil
}

func (c *Chatbot) HandleSlackEvents(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	eventType := vars["event_type"]
	switch eventType {
	case "message":
		var message slack.MessageEvent
		err := json.NewDecoder(r.Body).Decode(&message)
		if err != nil {
			log.Println(err)
			return
		}
		c.HandleMessage(message)
	default:
		log.Println("Unhandled event type:", eventType)
	}
}

func (c *Chatbot) HandleMessage(message slack.MessageEvent) {
	// Integrate with Dialogflow here
	fmt.Println("Received message:", message.Text)
	// TO DO: Implement Dialogflow integration
}

func main() {
	chatbot, err := NewChatbot("config.json")
	if err != nil {
		log.Fatal(err)
	}
	chatbot.Router.HandleFunc("/slack/events/{event_type}", chatbot.HandleSlackEvents).Methods("POST")
	log.Println("Chatbot running on port 8080")
	http.ListenAndServe(":8080", chatbot.Router)
}