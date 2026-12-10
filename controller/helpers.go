package controller

import (
	"context"
	"github/Aviral-235/Url_shortner_GO/model"
	"log"
	"math/rand/v2"
	"net/url"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func IsEmpty(url model.Url) bool {
	if url.UrlId == "" {
		return true
	}
	return false
}

const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func generateCode() string {
	code := make([]byte, 6)

	for i := range code {
		code[i] = chars[rand.IntN(len(chars))]
	}
	return string(code)

}

func IsValidUrl(link string) bool {
	u, err := url.ParseRequestURI(link)

	if err != nil {
		return false
	}
	return ((u.Scheme == "http" || u.Scheme == "https") && u.Host != "")
}

func IncrementCount(code string) {
	_, err := collection.UpdateOne(context.TODO(), bson.M{"code": code}, bson.M{"$inc": bson.M{"clicks": 1}})

	if err != nil {
		log.Fatal(err)
	}
}
