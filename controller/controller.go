package controller

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github/Aviral-235/Url_shortner_GO/model"

	"github.com/gorilla/mux"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

var collection *mongo.Collection

func Init(c *mongo.Collection) {
	collection = c
}

func Greetings(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode("Welcome to URL Shortner")

}

func Shorten_url(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var urlTemp model.Url
	err := json.NewDecoder(r.Body).Decode(&urlTemp)
	if err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if !IsValidUrl(urlTemp.UrlId) {
		http.Error(w, "Invalid url String", http.StatusBadRequest)
		return
	}

	if IsEmpty(urlTemp) {
		http.Error(w, "url is empty", http.StatusBadRequest)
		return
	}

	var code = ""
	saved := false
	for i := 0; i < 3; i++ {
		code = generateCode()

		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()

		_, err = collection.InsertOne(ctx, model.Link{
			Code:      code,
			LongURL:   urlTemp.UrlId,
			CreatedAt: time.Now(),
		})

		if err == nil {
			saved = true
			break
		} else if !mongo.IsDuplicateKeyError(err) { //checks if the error is something else other than a key duplicate error ie. something else went wrong
			http.Error(w, "could not save link", http.StatusInternalServerError)
			return
		}

	}
	if !saved {
		http.Error(w, "could not generate a unique code", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(model.Response{ResponseId: code})
}

func Redirect(w http.ResponseWriter, r *http.Request) {

	code := mux.Vars(r)["id"]

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	var link model.Link
	err := collection.FindOne(ctx, bson.M{"code": code}).Decode(&link)
	if errors.Is(err, mongo.ErrNoDocuments) {
		http.Error(w, "this code does not exist", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "something went wrong", http.StatusInternalServerError)
		return
	}

	IncrementCount(link.Code)

	http.Redirect(w, r, link.LongURL, http.StatusFound)

}

func StatsUrl(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	code := mux.Vars(r)["id"]

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	var link model.Link
	err := collection.FindOne(ctx, bson.M{"code": code}).Decode(&link)
	if errors.Is(err, mongo.ErrNoDocuments) {
		http.Error(w, "this code does not exist", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "something went wrong", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(model.StatsResponse{
		Code:      link.Code,
		LongURL:   link.LongURL,
		Clicks:    link.Clicks,
		CreatedAt: link.CreatedAt,
	})

}

func ShortenUrlWithAlias(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	var urlTemp model.Url

	err := json.NewDecoder(r.Body).Decode(&urlTemp)

	var alias string = urlTemp.Alias
	if err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if !IsValidUrl(urlTemp.UrlId) {
		http.Error(w, "Invalid url String", http.StatusBadRequest)
		return
	}

	if IsEmpty(urlTemp) {
		http.Error(w, "url is empty", http.StatusBadRequest)
		return
	}

	var code = ""
	saved := false
	if alias != "" {
		_, err := collection.InsertOne(context.Background(), model.Link{
			Code:      urlTemp.Alias,
			LongURL:   urlTemp.UrlId,
			CreatedAt: time.Now(),
		})

		if mongo.IsDuplicateKeyError(err) {
			http.Error(w, "Alias already taken", http.StatusConflict)
			return
		}
		if err != nil {
			http.Error(w, "Invalid alias", http.StatusBadGateway)
			return
		}

		json.NewEncoder(w).Encode(model.Response{ResponseId: alias})

	} else {
		for i := 0; i < 3; i++ {
			code = generateCode()

			ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
			defer cancel()

			_, err = collection.InsertOne(ctx, model.Link{
				Code:      code,
				LongURL:   urlTemp.UrlId,
				CreatedAt: time.Now(),
			})

			if err == nil {
				saved = true
				break
			} else if !mongo.IsDuplicateKeyError(err) { //checks if the error is something else other than a key duplicate error ie. something else went wrong
				http.Error(w, "could not save link", http.StatusInternalServerError)
				return
			}

		}
		if !saved {
			http.Error(w, "could not generate a unique code", http.StatusInternalServerError)
			return
		}
		json.NewEncoder(w).Encode(model.Response{ResponseId: code})
	}
}

//for frontend

//go:embed static/index.html

var indexPage []byte

func Home(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(indexPage)
}
