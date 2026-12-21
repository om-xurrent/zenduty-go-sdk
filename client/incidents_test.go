package client

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// An incident with a priority carries team_priority_object as an object, and
// a merged one carries merged_with as a number. Either one used to fail the
// decode, after the incident had already been created.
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
