package endpoints

import (
	"github.com/julienschmidt/httprouter"
	"github.com/yezooz/api/user/default_manager"
	"github.com/yezooz/api/user/request"
	"net/http"
)

func Feedback(w http.ResponseWriter, r *http.Request, _ httprouter.Params) {
	feedbackRequest := request.NewFeedbackFromHttpRequest(r)

	if feedbackRequest == nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	manager := user_manager.NewDefaultUserManagerFromRequest(r)
	if err := manager.StoreFeedback(feedbackRequest.Feedback); err != nil {
		w.WriteHeader(http.StatusBadRequest)
	} else {
		w.WriteHeader(http.StatusOK)
	}
}
