package controllers

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/resend/resend-go/v4"
	tlg "github.com/syosifov/learn-go/telegram"

	"github.com/gin-gonic/gin"
)

func Hello(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "Hello Gin!",
	})
}

func VarsTest(c *gin.Context) {
	variables := []string{"APP_PORT",
		"DB_HOST",
		"DB_USER",
		"DB_PASSWORD",
		"MY_MESSAGE"}
	varsMap := gin.H{}

	// Retrieve and print the values
	for _, key := range variables {
		value := os.Getenv(key)
		if value == "" {
			log.Printf("Warning: %s is not set\n", key)
		} else {
			fmt.Printf("%s: %s\n", key, value)
			varsMap[key] = value
		}
	}
	c.JSON(200, varsMap)
}

func TSendMessage(c *gin.Context) {
	type RequestBody struct {
		ChatID int64  `json:"chat_id"`
		Text   string `json:"text"`
	}

	var reqBody RequestBody
	if err := c.BindJSON(&reqBody); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request body"})
		return
	}

	if reqBody.ChatID == 0 || reqBody.Text == "" {
		c.JSON(400, gin.H{"error": "chat_id and text are required"})
		return
	}

	// Here you would typically send the message using your Telegram bot logic.
	// For demonstration purposes, we'll just log the message.
	log.Printf("Sending message to chat_id %d: %s", reqBody.ChatID, reqBody.Text)

	for i := range 3 {
		if i == 2 {
			tlg.SendMessage(reqBody.ChatID, reqBody.Text)
			break
		}
		tlg.SendMessage(reqBody.ChatID, ".")
		time.Sleep(1 * time.Second)
	}
	c.JSON(200, gin.H{"status": "Message sent"})
}

func SendMessage(c *gin.Context) {
	var params struct {
		Email string `json:"email" form:"email" binding:"required,email"`
	}
	if err := c.ShouldBind(&params); err != nil {
		c.JSON(400, gin.H{"error": "email is required"})
		return
	}

	client := resend.NewClient(os.Getenv("RESEND_API_KEY"))

	emailParams := &resend.SendEmailRequest{
		From:    "onboarding@resend.dev",
		To:      []string{params.Email},
		Subject: "Hello World",
		Html:    "<p>Congrats on sending your <strong>first email</strong>!</p>",
	}

	sent, err := client.Emails.Send(emailParams)
	if err != nil {
		log.Fatalf("failed to send email: %v", err)
	}

	log.Printf("email sent: %s", sent.Id)
	c.JSON(200, gin.H{"status": "Email sent"})
}
