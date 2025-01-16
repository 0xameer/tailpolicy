package main

import (
	_ "embed"
	"errors"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/google/go-jsonnet/formatter"
)

var (
	//go:embed static/index.tmpl
	index string
	tmpl  = template.Must(template.New("").Parse(index))
)

func Index(repoURL, repoLocation string) http.HandlerFunc {
	policyLocation := filepath.Join(repoLocation, "policy.jsonnet")
	policyOutLocation := filepath.Join(repoLocation, "policy.hujson")
	return func(w http.ResponseWriter, r *http.Request) {
		fn := func(w http.ResponseWriter, r *http.Request) error {
			repo, err := git.PlainOpen(repoLocation)
			if err != nil {
				return err
			}

			switch r.Method {
			case http.MethodGet:
				policyData, err := os.ReadFile(policyLocation)
				if err != nil {
					return err
				}
				content := string(policyData)
				return tmpl.Execute(w, map[any]any{
					"content": content,
					"error":   "",
				})
			case http.MethodPost:
				formContent := r.FormValue("content")
				formContent, err = formatter.Format("policy.jsonnet", formContent, formatter.DefaultOptions())
				if err != nil {
					return err
				}
				out, err := Transpile(strings.NewReader(formContent), repoURL)
				if err != nil {
					return err
				}
				if err := os.WriteFile(policyLocation, []byte(formContent), os.ModePerm); err != nil {
					return err
				}
				if err := os.WriteFile(policyOutLocation, []byte(out), os.ModePerm); err != nil {
					return err
				}
				tree, err := repo.Worktree()
				if err != nil {
					return err
				}
				if err := tree.AddGlob("policy.*"); err != nil {
					return err
				}
				if _, err := tree.Commit("update policy via tailpolicy", &git.CommitOptions{
					Author: &object.Signature{
						Name:  "tailpolicy",
						Email: "tailpolicy@example.com",
						When:  time.Now(),
					},
				}); err != nil {
					return err
				}
				if err := repo.Push(&git.PushOptions{}); err != nil {
					return err
				}
				http.Redirect(w, r, "/", http.StatusTemporaryRedirect)
				return nil
			default:
				return errors.New("method not allowed")
			}
		}
		if err := fn(w, r); err != nil {
			log.Printf("error during processing: %v", err)
			tmpl.Execute(w, map[any]any{
				"content": "",
				"error":   err.Error(),
			})
		}
	}
}
