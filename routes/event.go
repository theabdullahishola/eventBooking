package routes

import (
	"event-booking/models"

	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func getEvent(context *gin.Context) {
	eventID, err := strconv.ParseInt(context.Param("id"), 10, 64)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "incorrext id"})
		return
	}
	event, err := models.GetEventbyID(eventID)

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not fetch event by id"})
		return
	}
	context.JSON(http.StatusOK, event)
}

func getEvents(context *gin.Context) {
	events, err := models.GetAllEvents()

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not fetch event"})
		return
	}
	context.JSON(http.StatusOK, events)

}

func createEvent(context *gin.Context) {

	var event models.Event
	err := context.ShouldBindJSON(&event)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "could not post data"})
		return
	}
	userID := context.GetInt64("userId")
	event.UserID = userID
	err = event.Save()

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "could not crete event"})
		return
	}
	context.JSON(http.StatusAccepted, gin.H{"message": "event posted successfully"})

}
func UpdateEvent(context *gin.Context) {
	eventID, err := strconv.ParseInt(context.Param("id"), 10, 64)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "incorrext id"})
		return
	}
	userID := context.GetInt64("userId")
	event, err := models.GetEventbyID(eventID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "cant fetch event"})
		return
	}
	if event.UserID != userID {
		context.JSON(http.StatusUnauthorized, gin.H{"message":"unauthorized to update"})
		return
	}
	
	var updateEvent models.Event

	err = context.ShouldBindJSON(&updateEvent)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "cant parse id"})
		return
	}
	updateEvent.ID = eventID

	err = updateEvent.Update()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "cant update data"})
		return
	}
	context.JSON(http.StatusOK, gin.H{"MESSAGE": "UPDATE SUCCESS"})
}

func DeleteEvent(context *gin.Context) {
	eventID, err := strconv.ParseInt(context.Param("id"), 10, 64)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"message": "incorrext id"})
		return
	}
	userID:= context.GetInt64("userId")
	event, err := models.GetEventbyID(eventID)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "cant fetch event"})
		return
	}
	if event.UserID != userID {
		context.JSON(http.StatusUnauthorized, gin.H{"message":"unauthorized to delete"})
		return
	}
	err = event.Delete()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "cant delete event"})
		return
	}
	context.JSON(http.StatusOK, gin.H{"message": "delete success"})
}
