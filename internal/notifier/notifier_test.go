package notifier

import (
	"testing"

	"github.com/itsasarya/event-notifier/internal/models"
)

func TestFilterFissures(t *testing.T) {
	fissures := []models.Fissure{
		{ID: "1", MissionType: "Survival", Tier: "Lith", IsSteelPath: false},
		{ID: "2", MissionType: "Capture", Tier: "Lith", IsSteelPath: false},
		{ID: "3", MissionType: "Disruption", Tier: "Omnia", IsSteelPath: false},
		{ID: "4", MissionType: "Excavation", Tier: "Neo", IsSteelPath: true},
		{ID: "5", MissionType: "Disruption", Tier: "Neo", IsSteelPath: true},
	}

	got := FilterFissures(fissures)
	if len(got) != 1 {
		t.Fatalf("expected 1 matching fissure, got %d", len(got))
	}

	if got[0].ID != "5" {
		t.Fatalf("expected fissure 5 to be included, got %q", got[0].ID)
	}
}
