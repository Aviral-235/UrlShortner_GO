package main

import (
	"context"
	"fmt"
	"github/Aviral-235/Url_shortner_GO/controller"
	"github/Aviral-235/Url_shortner_GO/router"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found!", err)
	}
	uri := os.Getenv("connectionString")
	port :=os.Getenv("PORT")

	if(port==""){
		port="8080"
	}

	if uri == "" {
		log.Fatal("The connection string is empty")
	}

	clientOption := options.Client().ApplyURI(uri)

	client, err := mongo.Connect(clientOption)

	if err != nil {
		log.Fatal(err)
	}
	defer client.Disconnect(context.Background())

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Ping(ctx, nil); err != nil {
		log.Fatal(err)
	}

	coll := client.Database("urlshortener").Collection("links")

	_, err = coll.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "code", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		log.Fatal(err)
	}

	controller.Init(coll)

	fmt.Printf("MongoDB connection successfull")

	r := router.Router()
	log.Fatal(http.ListenAndServe(":"+port, r))

}
