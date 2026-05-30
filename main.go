package main

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/slack-go/slack"
)

func main(){
	err:=godotenv.Load()
	if err != nil {
		log.Fatal("Error Loading .env file")
	}
	api := slack.New(os.Getenv("SLACK_BOT_TOKEN"))
	channelArr := []string{os.Getenv("CHANNEL_ID")}
	fileArr := []string{"backend.pdf"}
	for i := 0; i < len(fileArr); i++ {
	    fi, err := os.Stat(fileArr[i])
    if err != nil {
        fmt.Printf("stat error: %s\n", err)
        return
    }
		params := slack.UploadFileParameters{
			Filename: string("backend.pdf"),
			Channel: channelArr[0],
			File:     fileArr[i],
			 FileSize: int(fi.Size()),
		}
		file, err := api.UploadFile(params)
		if err != nil {
			fmt.Printf("%s\n", err)
			return
		}
		fmt.Printf("Name: %s", file.Title)
	}

}