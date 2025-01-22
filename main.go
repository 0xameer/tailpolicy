package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	iofs "io/fs"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"

	"github.com/go-git/go-git/v5"
	"go.jolheiser.com/tailpolicy/static"
	"go.jolheiser.com/tailroute"
)

var (
	//go:embed static/prism.js
	prismJS []byte
	//go:embed static/prism.css
	prismCSS []byte
	//go:embed static/ctp.css
	ctpCSS []byte
)

func maine() error {
	args, fs := Flags()
	if err := fs.Parse(os.Args[1:]); err != nil {
		return err
	}
	if args.AuthKey != "" {
		os.Setenv("TS_AUTHKEY", args.AuthKey)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", Index(args.RepoUrl, args.RepoLocation))
	mux.HandleFunc("/preview", preview(args.RepoUrl))
	mux.HandleFunc("/tailwind.css", static.TailwindHandler)
	mux.HandleFunc("/prism.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript")
		w.Write(prismJS)
	})
	mux.HandleFunc("/prism.css", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css")
		w.Write(prismCSS)
	})
	mux.HandleFunc("/ctp.css", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css")
		w.Write(ctpCSS)
	})
	r := tailroute.Router{
		Tailnet: mux,
	}

	if _, err := os.Stat(args.RepoLocation); errors.Is(err, iofs.ErrNotExist) {
		if err := os.MkdirAll(filepath.Dir(args.RepoLocation), os.ModePerm); err != nil {
			return err
		}
		if _, err := git.PlainClone(args.RepoLocation, false, &git.CloneOptions{
			URL: args.RepoOrigin,
		}); err != nil {
			return err
		}
	}

	go func() {
		fmt.Printf("Tailnet listening on http://%s\n", args.Hostname)
		if err := r.Serve(args.Hostname, args.DataDir); err != nil {
			panic(err)
		}
	}()

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Kill, os.Interrupt)
	<-ch

	return nil
}

func preview(repoURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Input string
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		out, err := Transpile(strings.NewReader(req.Input), repoURL)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Write([]byte(out))
	}
}

func main() {
	if err := maine(); err != nil {
		fmt.Println(err)
	}
}
