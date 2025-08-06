package models

import "strings"

// Form represents a single submission row in the forms table.
type Form struct {
	FormID           int    `json:"form_id"`
	UserID           string `json:"user_id"`
	PatientID        string `json:"patient_id"`
	PatientName      string `json:"patient_name"`
	Question1Answer  string `json:"question1_answer"`
	Question2Answer  string `json:"question2_answer"`
	Question3Answer  string `json:"question3_answer"`
	Question4Answer  string `json:"question4_answer"`
	Question5AAnswer string `json:"question5a_answer"`
	Question5BAnswer string `json:"question5b_answer"`
	Question6AAnswer string `json:"question6a_answer"`
	Question6BAnswer string `json:"question6b_answer"`
	Question7AAnswer string `json:"question7a_answer"`
	Question7BAnswer string `json:"question7b_answer"`
	Question7CAnswer string `json:"question7c_answer"`
	Question7DAnswer string `json:"question7d_answer"`
	Question8AAnswer string `json:"question8a_answer"`
	Question8BAnswer string `json:"question8b_answer"`
	Question9AAnswer string `json:"question9a_answer"`
	Question9BAnswer string `json:"question9b_answer"`
	Question10AAnswer string `json:"question10a_answer"`
	Question10BAnswer string `json:"question10b_answer"`
	Question11AAnswer string `json:"question11a_answer"`
	Question11BAnswer string `json:"question11b_answer"`
	Question12AAnswer string `json:"question12a_answer"`
	Question12BAnswer string `json:"question12b_answer"`
	Question13AAnswer string `json:"question13a_answer"`
	Question13BAnswer string `json:"question13b_answer"`
	Question14AAnswer string `json:"question14a_answer"`
	Question14BAnswer string `json:"question14b_answer"`
	Question14CAnswer string `json:"question14c_answer"`
	Question14DAnswer string `json:"question14d_answer"`
	Question15AAnswer string `json:"question15a_answer"`
	Question15BAnswer string `json:"question15b_answer"`
	Question15CAnswer string `json:"question15c_answer"`
	Question15DAnswer string `json:"question15d_answer"`
	Question16AAnswer string `json:"question16a_answer"`
	Question16BAnswer string `json:"question16b_answer"`
	Question17AAnswer string `json:"question17a_answer"`
	Question17BAnswer string `json:"question17b_answer"`
	Question18AAnswer string `json:"question18a_answer"`
	Question18BAnswer string `json:"question18b_answer"`
	Question19AAnswer string `json:"question19a_answer"`
	Question19BAnswer string `json:"question19b_answer"`
	Question20AAnswer string `json:"question20a_answer"`
	Question20BAnswer string `json:"question20b_answer"`
	Timestamp        string `json:"timestamp"`
	Comment          string `json:"comment"`
}

// ApplyDefaults fills optional string fields with the provided fallback value when empty.
func (f *Form) ApplyDefaults(fallback string) {
	targets := []*string{
		&f.Question5BAnswer, &f.Question6BAnswer, &f.Question7BAnswer,
		&f.Question7CAnswer, &f.Question7DAnswer, &f.Question8BAnswer,
		&f.Question9BAnswer, &f.Question10BAnswer, &f.Question11BAnswer,
		&f.Question12BAnswer, &f.Question13BAnswer, &f.Question14BAnswer,
		&f.Question14CAnswer, &f.Question14DAnswer, &f.Question15BAnswer,
		&f.Question15CAnswer, &f.Question15DAnswer, &f.Question16BAnswer,
		&f.Question17BAnswer, &f.Question18BAnswer, &f.Question19BAnswer,
		&f.Question20BAnswer, &f.Timestamp, &f.Comment,
	}

	for _, target := range targets {
		if strings.TrimSpace(*target) == "" {
			*target = fallback
		}
	}
}

// InsertParams returns the values in the sequence expected by the INSERT statement.
func (f *Form) InsertParams() []any {
	return []any{
		f.UserID,
		f.PatientID,
		f.PatientName,
		f.Question1Answer,
		f.Question2Answer,
		f.Question3Answer,
		f.Question4Answer,
		f.Question5AAnswer,
		f.Question5BAnswer,
		f.Question6AAnswer,
		f.Question6BAnswer,
		f.Question7AAnswer,
		f.Question7BAnswer,
		f.Question7CAnswer,
		f.Question7DAnswer,
		f.Question8AAnswer,
		f.Question8BAnswer,
		f.Question9AAnswer,
		f.Question9BAnswer,
		f.Question10AAnswer,
		f.Question10BAnswer,
		f.Question11AAnswer,
		f.Question11BAnswer,
		f.Question12AAnswer,
		f.Question12BAnswer,
		f.Question13AAnswer,
		f.Question13BAnswer,
		f.Question14AAnswer,
		f.Question14BAnswer,
		f.Question14CAnswer,
		f.Question14DAnswer,
		f.Question15AAnswer,
		f.Question15BAnswer,
		f.Question15CAnswer,
		f.Question15DAnswer,
		f.Question16AAnswer,
		f.Question16BAnswer,
		f.Question17AAnswer,
		f.Question17BAnswer,
		f.Question18AAnswer,
		f.Question18BAnswer,
		f.Question19AAnswer,
		f.Question19BAnswer,
		f.Question20AAnswer,
		f.Question20BAnswer,
		f.Timestamp,
		f.Comment,
	}
}