package client

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// team_priority_object is an object and merged_with a number.
func TestCreateIncidentDecodesPriorityAndMergedWith(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"incident_number":42,"title":"db down","team_priority":"p-1","merged_with":7,
			"team_priority_object":{"unique_id":"p-1","name":"P1","description":"","color":"red"}}`))
	}))
	defer server.Close()
	c, _ := NewClient(&Config{BaseURL: server.URL, Token: "t"})

	incident, err := c.Incidents.CreateIncident(&Incident{Service: "s", Title: "db down"})
	if err != nil {
		t.Fatal(err)
	}
	if incident.IncidentNumber != 42 || incident.TeamPriorityObject == nil || incident.TeamPriorityObject.Name != "P1" {
		t.Errorf("incident = %+v", incident)
	}
	if incident.MergedWith == nil || *incident.MergedWith != 7 {
		t.Errorf("merged_with = %v, want 7", incident.MergedWith)
	}
}

// Without a priority or a merge both come back as null.
func TestCreateIncidentDecodesNullPriority(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"incident_number":43,"team_priority":null,"team_priority_object":null,"merged_with":null}`))
	}))
	defer server.Close()
	c, _ := NewClient(&Config{BaseURL: server.URL, Token: "t"})

	incident, err := c.Incidents.CreateIncident(&Incident{Service: "s", Title: "db down"})
	if err != nil {
		t.Fatal(err)
	}
	if incident.TeamPriorityObject != nil || incident.MergedWith != nil {
		t.Errorf("incident = %+v, want no priority object and no merge", incident)
	}
}

// A move is addressed by the incident's unique_id and names the new service.
func TestMoveIncident(t *testing.T) {
	var got string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		got = r.Method + " " + r.URL.Path + " " + string(body)
		w.Write([]byte(`{"detail":"Incident moved","incident":42}`))
	}))
	defer server.Close()
	c, _ := NewClient(&Config{BaseURL: server.URL, Token: "t"})

	if err := c.Incidents.MoveIncident("inc-uid", "svc-uid"); err != nil {
		t.Fatal(err)
	}
	if want := `POST /api/incidents/inc-uid/move/ {"service":"svc-uid"}`; got != want {
		t.Errorf("request = %s, want %s", got, want)
	}

	refused := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"detail":"Resolved incidents can't be moved."}`))
	}))
	defer refused.Close()
	c, _ = NewClient(&Config{BaseURL: refused.URL, Token: "t"})
	if err := c.Incidents.MoveIncident("inc-uid", "svc-uid"); err == nil {
		t.Error("a refused move returned no error")
	}
}
