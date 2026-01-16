package handlers

import (
	"net/http"

	"github.com/krishna-kolasani/dhriti/components"
)

func HomePageHandler(w http.ResponseWriter, r *http.Request) {
	component := components.Files(Scan("/"))
	component.Render(r.Context(), w)
}
