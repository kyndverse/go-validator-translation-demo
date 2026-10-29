package handlers

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/kyndverse/go-validator-translation/models"
	"github.com/kyndverse/go-validator-translation/validator"
	"html/template"
)

// FormData represents the data needed for form rendering
// Includes both the user input and any validation errors
type FormData struct {
	User  models.User
	Errors map[string]string
	Action string
	Method string
	Title  string
}

// IndexHandler handles GET / requests
// Displays the empty form for user input
func IndexHandler(w http.ResponseWriter, r *http.Request) {
	// Only handle GET requests
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Load and execute the form template
	tmpl, err := template.ParseFiles("templates/form.html")
	if err != nil {
		http.Error(w, fmt.Sprintf("Error loading template: %v", err), http.StatusInternalServerError)
		return
	}

	// Create form data with empty user and errors
	formData := FormData{
		User: models.User{},
		Errors: map[string]string{},
		Action: "/submit",
		Method: "POST",
		Title:  "User Registration Form",
	}

	// Execute template and write response
	tmpl.Execute(w, formData)
}

// SubmitHandler handles POST /submit requests
// Validates form data and either shows errors or success
func SubmitHandler(w http.ResponseWriter, r *http.Request) {
	// Parse form data
	if err := r.ParseForm(); err != nil {
		http.Error(w, fmt.Sprintf("Error parsing form: %v", err), http.StatusBadRequest)
		return
	}

	// Create user struct from form data
	user := models.User{
		Name:  r.FormValue("name"),
		Email: r.FormValue("email"),
		Age:   parseAge(r.FormValue("age")),
	}

	// Initialize validator
	val, err := validator.NewValidator()
	if err != nil {
		http.Error(w, fmt.Sprintf("Error initializing validator: %v", err), http.StatusInternalServerError)
		return
	}

	// Validate user struct
	errors := val.ValidateStruct(user)

	// If validation fails, re-render form with errors and pre-filled data
	if errors != nil {
		// Load and execute the form template
		tmpl, err := template.ParseFiles("templates/form.html")
		if err != nil {
			http.Error(w, fmt.Sprintf("Error loading template: %v", err), http.StatusInternalServerError)
			return
		}

		// Create form data with user input and errors
		formData := FormData{
			User:  user,
			Errors: errors,
			Action: "/submit",
			Method: "POST",
			Title:  "User Registration Form (with errors)",
		}

		// Execute template and write response
		tmpl.Execute(w, formData)
		return
	}

	// If validation passes, redirect to success page
	http.Redirect(w, r, "/success", http.StatusSeeOther)
}

// SuccessHandler handles GET /success requests
// Displays success message after successful validation
func SuccessHandler(w http.ResponseWriter, r *http.Request) {
	// Only handle GET requests
	if r.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse success template
	tmpl, err := template.ParseFiles("templates/success.html")
	if err != nil {
		http.Error(w, fmt.Sprintf("Error loading template: %v", err), http.StatusInternalServerError)
		return
	}

	// Create data for success page
	successData := struct {
		Title string
		User  models.User
	}{
		Title: "Registration Successful!",
		User:  models.User{}, // Could store user info here if needed
	}

	// Execute template and write response
	tmpl.Execute(w, successData)
}

// Helper function to parse age from form string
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