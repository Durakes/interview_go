package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

func main() {
	connStr := "user=RazerUser password=10316288427 dbname=interview host=localhost port=5432 sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Error opening conection:", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("Failing connecting to PostgreSQL:", err)
	}
	fmt.Println("Connected to  PostgreSQL")

	http.HandleFunc("POST /events", createEventHandler(db))
	http.HandleFunc("GET /events", listEventsHandler(db))
	http.HandleFunc("GET /events/{id}", getEventByIDHandler(db))

	fmt.Println("server running http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

type Event struct {
	ID          uuid.UUID `json:"id"`
	Title       string    `json:"title"` // max 100 characters
	Description string    `json:"description,omitempty"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
	CreatedAt   time.Time `json:"created_at"`
}

type EventRequest struct {
	Title       string    `json:"title"`
	Description string    `json:"description,omitempty"`
	StartTime   time.Time `json:"start_time"`
	EndTime     time.Time `json:"end_time"`
}

func createEventHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var newEvent EventRequest
		err := json.NewDecoder(r.Body).Decode(&newEvent)
		if err != nil {
			http.Error(w, "Invalid request payload", http.StatusBadRequest)
			return
		}

		if !validateTitle(newEvent.Title) {
			http.Error(w, "Invalid title", http.StatusBadRequest)
			return
		}

		if !validateTime(newEvent.StartTime, newEvent.EndTime) {
			http.Error(w, "Invalid time range", http.StatusBadRequest)
			return
		}

		createdEvent := Event{
			ID:          uuid.New(),
			Title:       newEvent.Title,
			Description: newEvent.Description,
			StartTime:   newEvent.StartTime,
			EndTime:     newEvent.EndTime,
			CreatedAt:   time.Now(),
		}

		_, err = db.Exec(`INSERT INTO events (id, title, description, start_time, end_time, created_at) VALUES ($1, $2, $3, $4, $5, $6)`,
			createdEvent.ID,
			createdEvent.Title,
			createdEvent.Description,
			createdEvent.StartTime,
			createdEvent.EndTime,
			createdEvent.CreatedAt,
		)

		if err != nil {
			http.Error(w, "Failed to create event", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(createdEvent)

	}
}

func listEventsHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.Query(`SELECT id, title, description, start_time, end_time, created_at FROM events ORDER BY start_time ASC`)
		if err != nil {
			http.Error(w, "Failed to fetch events", http.StatusInternalServerError)
			return
		}
		defer rows.Close()
		var events []Event
		for rows.Next() {
			var event Event
			err := rows.Scan(&event.ID, &event.Title, &event.Description, &event.StartTime, &event.EndTime, &event.CreatedAt)
			if err != nil {
				http.Error(w, "Failed to scan event", http.StatusInternalServerError)
				return
			}
			events = append(events, event)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(events)
	}
}

func getEventByIDHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := r.URL.Query().Get("id")

		var event Event
		err := db.QueryRow(`SELECT id, title, description, start_time, end_time, created_at FROM events WHERE id = $1`, idStr).Scan(
			&event.ID, &event.Title, &event.Description, &event.StartTime, &event.EndTime, &event.CreatedAt)
		if err == sql.ErrNoRows {
			http.Error(w, "Event not found", http.StatusNotFound)
			return
		}
		if err != nil {
			http.Error(w, "Failed to fetch event", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(event)
	}
}

func validateTitle(title string) bool {
	return len(title) > 0 && len(title) <= 100
}

func validateTime(startTime, endTime time.Time) bool {
	return startTime.Before(endTime)
}

// Objective: Assess your ability to design and implement a performant, idiomatic Golang RESTful API service with PostgreSQL integration, focusing on concurrency,
// JSON handling, and database interaction. Challenge Description You are tasked with building a simple backend service in Go that manages a collection of "Events".
// Each Event has the following fields:

//id (UUID, primary key)

//title (string, max 100 characters)

//description (string, optional)

//start_time (timestamp)

//end_time (timestamp)

//created_at (timestamp, auto-set on creation)

//Your service should expose a RESTful API with the following endpoints:

//Create Event
//
//POST /events
//
//Accepts a JSON payload with title, description, start_time, and end_time.
//
//Validates that title is non-empty and <= 100 characters, start_time is before end_time.
//
//Inserts the event into a PostgreSQL database, generating a UUID for id and setting created_at to current time.
//
//Returns the created event as JSON with HTTP 201 status.
//
//List Events
//
//GET /events
//
//Returns a JSON array of all events ordered by start_time ascending.
//
//Get Event by ID
//
//GET /events/{id}
//
//Returns the event with the specified UUID or 404 if not found.
