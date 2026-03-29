package main

import (
	"net/http"

	"github.com/LynxSumit/Clipr/handler"
	"github.com/LynxSumit/Clipr/repository"
	"github.com/LynxSumit/Clipr/service"
	"github.com/LynxSumit/Clipr/utils"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	repo := repository.NewURLRepository()
	s := service.NewURLService(repo)
	h := handler.NewURLHandler(s)
	http.HandleFunc("/api/v1/urls", h.HandleShortenURL)
	http.HandleFunc("/", h.HandleClipRedirect)
	err := http.ListenAndServe(":" + utils.GoDotEnvVariable("PORT"), nil)
	if err != nil {
		panic(err)
	}
}
