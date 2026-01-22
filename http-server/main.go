package main

import (
	"errors"
	"fmt"
	"html/template"
	"net/http"
	al "url-shortener/internal/alias"
	config "url-shortener/internal/config"
	logger "url-shortener/internal/logger"
	sqlite "url-shortener/internal/sqlite"

	chi "github.com/go-chi/chi/v5"
)

func main() {
	var cfg *config.Config = config.LoadConfig()
	writer := logger.NewLogWriter()
	log := logger.SetUpLogger(cfg.Env, writer)

	storage, err := sqlite.Load(cfg.StoragePath)
	if err != nil {
		log.Error(fmt.Sprintf("./http-server/main.go - %s", err))
	}

	router := chi.NewRouter()

	// Маршрутизация
	router.Get("/", func(w http.ResponseWriter, r *http.Request) {
		data := map[string]string{
			"incorrect_alias":   "0",
			"incorrect_url":     "0",
			"alias":             "",
			"empty_alias":       "0",
			"non_unique_alias":  "0",
			"non_unique_url":    "",
			"some_error":        "0",
			"insertation_error": "0",
		}
		temp, _ := template.ParseFiles("./frontend/templates/home.html")
		temp.Execute(w, data)
	})

	router.Post("/", func(w http.ResponseWriter, r *http.Request) {
		data := map[string]string{
			"incorrect_alias":   "0",
			"incorrect_url":     "0",
			"alias":             "",
			"empty_alias":       "0",
			"non_unique_alias":  "0",
			"non_unique_url":    "",
			"some_error":        "0",
			"insertation_error": "0",
		}
		temp, _ := template.ParseFiles("./frontend/templates/home.html")

		if err = r.ParseForm(); err != nil {
			temp.Execute(w, data)
			return
		}

		url := r.Form.Get("url")
		alias := r.Form.Get("alias")
		button_go := r.Form.Get("button-go")
		button_random := r.Form.Get("button-random")

		resp, err := http.Get(url)
		if err == nil {
			if button_go == "1" {
				if !al.CheckAlias(alias) {
					data["incorrect_alias"] = "1"
				} else if len(alias) == 0 {
					data["empty_alias"] = "1"
				} else {
					non_inserted_alias, err := storage.SaveURL(alias, url)
					if errors.Is(err, sqlite.ErrAliasExists) {
						data["non_unique_alias"] = "1"
					} else if errors.Is(err, sqlite.ErrUrlExists) {
						data["non_unique_url"] = non_inserted_alias
						data["alias"] = alias
					} else if err != nil {
						data["some_error"] = "1"
					} else {
						// Проблем не возникло
						data["alias"] = alias
					}
				}
			} else if button_random == "1" {
				complete := false
				for i := 1000; i != 0; i-- {
					alias = al.RandomAlias()
					non_inserted_alias, err := storage.SaveURL(alias, url)
					if err == nil {
						complete = true
						data["alias"] = alias
						break
					} else if i == 1000 && errors.Is(err, sqlite.ErrUrlExists) { // для скорости только в первый раз делаем проверку
						complete = true
						data["non_unique_url"] = non_inserted_alias
						data["alias"] = non_inserted_alias
						break
					} else if !errors.Is(err, sqlite.ErrAliasExists) {
						complete = true
						data["some_error"] = "1"
						break
					}
				}
				if !complete {
					data["insertation_error"] = "1"
				}
			}
			resp.Body.Close()
		} else {
			data["incorrect_url"] = "1"
		}

		temp.Execute(w, data)
	})

	router.Get("/{alias}", func(w http.ResponseWriter, r *http.Request) {
		alias := chi.URLParam(r, "alias")
		url, err := storage.GetURL(alias)
		if err != nil {
			http.Error(w, "Page not found.", http.StatusNotFound)
			return
		}
		http.Redirect(w, r, url, http.StatusFound)
	})

	// Стили, скрипты и тд...
	fs := http.FileServer(http.Dir("./frontend/public/"))
	router.Handle("/frontend/public/*", http.StripPrefix("/frontend/public/", fs))

	http.ListenAndServe("0.0.0.0:8000", router)
}
