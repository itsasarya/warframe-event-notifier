package models

import "time"

// Fissure represents the subset of fields used from the WarframeStat API fissure object.
// The API may include more fields; only the ones required by this service are modelled.
type Fissure struct {
	ID          string `json:"id"`
	MissionType string `json:"missionType"`
	Node        string `json:"node"`
	IsSteelPath bool   `json:"isHard"`
	Tier        string `json:"tier"`
	Expiry      string `json:"expiry"` // ISO8601 time string
	Enemy       string `json:"enemy"`
}

// ExpiryTime parses the Expiry field into time.Time. If parsing fails, zero time is returned and an error.
func (f Fissure) ExpiryTime() (time.Time, error) {
	if f.Expiry == "" {
		return time.Time{}, nil
	}
	t, err := time.Parse(time.RFC3339, f.Expiry)
	if err != nil {
		// Try without timezone
		return time.Time{}, err
	}
	return t, nil
}
