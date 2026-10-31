package handlers

import (
	"fmt"
	"log"
	"net/http"
	"strconv"

	"html/template"

	"github.com/kyndverse/go-validator-translation/models"
	"github.com/kyndverse/go-validator-translation/validator"
)

type FormData struct {
	User   models.User
	Errors map[string]string
	Action string
	Method string
	Title  string
}

var (
	formTmpl    = template.Must(template.ParseFiles("templates/base.html", "templates/form.html"))
	successTmpl = template.Must(template.ParseFiles("templates/base.html", "templates/success.html"))
)

func render(w http.ResponseWriter, t *template.Template, data any) {
	if err := t.ExecuteTemplate(w, "base.html", data); err != nil {
		log.Printf("template execute error: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	formData := FormData{
		User:   models.User{},
		Errors: map[string]string{},
		Action: "/submit",
		Method: "POST",
		Title:  "User Registration Form",
	}

	render(w, formTmpl, formData)
}

func SubmitHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, fmt.Sprintf("Error parsing form: %v", err), http.StatusBadRequest)
		return
	}

	user := models.User{
		Name:  r.FormValue("name"),
		Email: r.FormValue("email"),
		Age:   parseAge(r.FormValue("age")),
	}

	val, err := validator.NewValidator()
	if err != nil {
		http.Error(w, fmt.Sprintf("Error initializing validator: %v", err), http.StatusInternalServerError)
		return
	}

	errors := val.ValidateStruct(user)

	if errors != nil {
		formData := FormData{
			User:   user,
			Errors: errors,
			Action: "/submit",
			Method: "POST",
			Title:  "User Registration Form (with errors)",
		}

		render(w, formTmpl, formData)
		return
	}

	http.Redirect(w, r, "/success", http.StatusSeeOther)
}

func SuccessHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	successData := struct {
		Title string
		User  models.User
	}{
		Title: "Registration Successful!",
		User:  models.User{},
	}

	render(w, successTmpl, successData)
}

func parseAge(ageStr string) int {
	if ageStr == "" {
		return 0
	}

	age, err := strconv.Atoi(ageStr)
	if err != nil {
		return 0
	}

	return age
}
