package datedrop

import "encoding/json"

// Ingest populates the store with DateDrop data from a JSON payload.
func Ingest(s Store, data []byte) error {
	var dds []DateDrop
	if err := json.Unmarshal(data, &dds); err != nil {
		return err
	}

	for _, dd := range dds {
		if err := dd.Validate(); err != nil {
			return err
		}
		if err := s.Create(&dd); err != nil {
			return err
		}
	}
	return nil
}