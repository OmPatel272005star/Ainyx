	package models

	import (
		"encoding/json"
		"time"
	)

	// Date is a custom type for handling date-only values in "YYYY-MM-DD" format
	type Date struct {
		time.Time
	}

	// UnmarshalJSON implements the json.Unmarshaler interface
	func (d *Date) UnmarshalJSON(b []byte) error {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		
		t, err := time.Parse("2006-01-02", s)
		if err != nil {
			return err
		}
		
		d.Time = t
		return nil
	}

	// MarshalJSON implements the json.Marshaler interface
	func (d Date) MarshalJSON() ([]byte, error) {
		return json.Marshal(d.Format("2006-01-02"))
	}

	type User struct {
		ID   int    `json:"id"`
		Name string `json:"name" validate:"required"`
		DOB  Date   `json:"dob" validate:"required"`
		Age  int    `json:"age,omitempty"`
	}
