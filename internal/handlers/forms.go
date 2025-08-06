package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/labstack/echo/v4"

	"googleform2/models"
)

const (
	queryAllForms              = "SELECT * FROM public.forms ORDER BY form_id ASC;"
	queryByUserID              = "SELECT * FROM public.forms WHERE user_id = $1 ORDER BY form_id ASC;"
	queryByFormID              = "SELECT * FROM public.forms WHERE form_id = $1 ORDER BY form_id ASC;"
	queryByUserAndFormID       = "SELECT * FROM public.forms WHERE user_id = $1 AND form_id = $2 ORDER BY form_id ASC;"
	queryByUserAndPatientID    = "SELECT * FROM public.forms WHERE user_id = $1 AND patient_id = $2 ORDER BY form_id ASC;"
	queryByUserAndQuestion5A   = "SELECT * FROM public.forms WHERE user_id = $1 AND question5a_answer = $2 ORDER BY form_id ASC;"
	queryByUserAndQuestion5B   = "SELECT * FROM public.forms WHERE user_id = $1 AND question5b_answer = $2 ORDER BY form_id ASC;"
	insertFormSQL              = `INSERT INTO forms (user_id, patient_id, patient_name, question1_answer, question2_answer, question3_answer, question4_answer, question5a_answer, question5b_answer, question6a_answer, question6b_answer, question7a_answer, question7b_answer, question7c_answer, question7d_answer, question8a_answer, question8b_answer, question9a_answer, question9b_answer, question10a_answer, question10b_answer, question11a_answer, question11b_answer, question12a_answer, question12b_answer, question13a_answer, question13b_answer, question14a_answer, question14b_answer, question14c_answer, question14d_answer, question15a_answer, question15b_answer, question15c_answer, question15d_answer, question16a_answer, question16b_answer, question17a_answer, question17b_answer, question18a_answer, question18b_answer, question19a_answer, question19b_answer, question20a_answer, question20b_answer, timestamp, comment) VALUES (@user_id, @patient_id, @patient_name, @question1_answer, @question2_answer, @question3_answer, @question4_answer, @question5a_answer, @question5b_answer, @question6a_answer, @question6b_answer, @question7a_answer, @question7b_answer, @question7c_answer, @question7d_answer, @question8a_answer, @question8b_answer, @question9a_answer, @question9b_answer, @question10a_answer, @question10b_answer, @question11a_answer, @question11b_answer, @question12a_answer, @question12b_answer, @question13a_answer, @question13b_answer, @question14a_answer, @question14b_answer, @question14c_answer, @question14d_answer, @question15a_answer, @question15b_answer, @question15c_answer, @question15d_answer, @question16a_answer, @question16b_answer, @question17a_answer, @question17b_answer, @question18a_answer, @question18b_answer, @question19a_answer, @question19b_answer, @question20a_answer, @question20b_answer, @timestamp, @comment);`
)

// FormHandler bundles DB dependencies for HTTP handlers.
type FormHandler struct {
	db            *pgxpool.Pool
	defaultAnswer string
}

// NewFormHandler creates a new handler set backed by the given pool.
func NewFormHandler(db *pgxpool.Pool, defaultAnswer string) *FormHandler {
	return &FormHandler{
		db:            db,
		defaultAnswer: defaultAnswer,
	}
}

// Register wires the HTTP routes.
func (h *FormHandler) Register(e *echo.Echo) {
	e.GET("/", h.GetAllForms)
	e.POST("/form", h.CreateForm)
	e.GET("/:id", h.GetFormsByUserID)
	e.GET("/form/:formid", h.GetFormsByFormID)
	e.GET("/form/:formid/:id", h.GetFormByUserAndFormID)
	e.GET("/:id/:patientid", h.GetFormsByUserAndPatientID)
	e.GET("/:id/answer5a/:answer5a", h.GetFormsByUserAndAnswer5A)
	e.GET("/:id/answer5b/:answer5b", h.GetFormsByUserAndAnswer5B)
}

// CreateForm handles POST /form
func (h *FormHandler) CreateForm(c echo.Context) error {
	form := new(models.Form)
	if err := c.Bind(form); err != nil {
		return c.String(http.StatusBadRequest, "Invalid request body")
	}

	form.ApplyDefaults(h.defaultAnswer)

	ctx, cancel := context.WithTimeout(c.Request().Context(), 15*time.Second)
	defer cancel()

	args := pgx.NamedArgs{
		"user_id":            form.UserID,
		"patient_id":         form.PatientID,
		"patient_name":       form.PatientName,
		"question1_answer":   form.Question1Answer,
		"question2_answer":   form.Question2Answer,
		"question3_answer":   form.Question3Answer,
		"question4_answer":   form.Question4Answer,
		"question5a_answer":  form.Question5AAnswer,
		"question5b_answer":  form.Question5BAnswer,
		"question6a_answer":  form.Question6AAnswer,
		"question6b_answer":  form.Question6BAnswer,
		"question7a_answer":  form.Question7AAnswer,
		"question7b_answer":  form.Question7BAnswer,
		"question7c_answer":  form.Question7CAnswer,
		"question7d_answer":  form.Question7DAnswer,
		"question8a_answer":  form.Question8AAnswer,
		"question8b_answer":  form.Question8BAnswer,
		"question9a_answer":  form.Question9AAnswer,
		"question9b_answer":  form.Question9BAnswer,
		"question10a_answer": form.Question10AAnswer,
		"question10b_answer": form.Question10BAnswer,
		"question11a_answer": form.Question11AAnswer,
		"question11b_answer": form.Question11BAnswer,
		"question12a_answer": form.Question12AAnswer,
		"question12b_answer": form.Question12BAnswer,
		"question13a_answer": form.Question13AAnswer,
		"question13b_answer": form.Question13BAnswer,
		"question14a_answer": form.Question14AAnswer,
		"question14b_answer": form.Question14BAnswer,
		"question14c_answer": form.Question14CAnswer,
		"question14d_answer": form.Question14DAnswer,
		"question15a_answer": form.Question15AAnswer,
		"question15b_answer": form.Question15BAnswer,
		"question15c_answer": form.Question15CAnswer,
		"question15d_answer": form.Question15DAnswer,
		"question16a_answer": form.Question16AAnswer,
		"question16b_answer": form.Question16BAnswer,
		"question17a_answer": form.Question17AAnswer,
		"question17b_answer": form.Question17BAnswer,
		"question18a_answer": form.Question18AAnswer,
		"question18b_answer": form.Question18BAnswer,
		"question19a_answer": form.Question19AAnswer,
		"question19b_answer": form.Question19BAnswer,
		"question20a_answer": form.Question20AAnswer,
		"question20b_answer": form.Question20BAnswer,
		"timestamp":          form.Timestamp,
		"comment":            form.Comment,
	}

	if _, err := h.db.Exec(ctx, insertFormSQL, args); err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "failed to insert form"})
	}

	return c.JSON(http.StatusCreated, echo.Map{"status": "success"})
}

func (h *FormHandler) GetAllForms(c echo.Context) error {
	return h.queryAndRespond(c, queryAllForms)
}

func (h *FormHandler) GetFormsByUserID(c echo.Context) error {
	return h.queryAndRespond(c, queryByUserID, c.Param("id"))
}

func (h *FormHandler) GetFormsByFormID(c echo.Context) error {
	return h.queryAndRespond(c, queryByFormID, c.Param("formid"))
}

func (h *FormHandler) GetFormByUserAndFormID(c echo.Context) error {
	return h.queryAndRespond(c, queryByUserAndFormID, c.Param("id"), c.Param("formid"))
}

func (h *FormHandler) GetFormsByUserAndPatientID(c echo.Context) error {
	return h.queryAndRespond(c, queryByUserAndPatientID, c.Param("id"), c.Param("patientid"))
}

func (h *FormHandler) GetFormsByUserAndAnswer5A(c echo.Context) error {
	return h.queryAndRespond(c, queryByUserAndQuestion5A, c.Param("id"), c.Param("answer5a"))
}

func (h *FormHandler) GetFormsByUserAndAnswer5B(c echo.Context) error {
	return h.queryAndRespond(c, queryByUserAndQuestion5B, c.Param("id"), c.Param("answer5b"))
}

func (h *FormHandler) queryAndRespond(c echo.Context, query string, args ...any) error {
	ctx, cancel := context.WithTimeout(c.Request().Context(), 15*time.Second)
	defer cancel()

	forms, err := h.queryForms(ctx, query, args...)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "failed to query forms"})
	}

	if len(forms) == 0 {
		return c.JSON(http.StatusNotFound, echo.Map{"message": "no forms found"})
	}

	data, err := json.Marshal(forms)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "failed to marshal response"})
	}

	return c.Blob(http.StatusOK, echo.MIMEApplicationJSON, data)
}

func (h *FormHandler) queryForms(ctx context.Context, query string, args ...any) ([]models.Form, error) {
	rows, err := h.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var forms []models.Form
	for rows.Next() {
		form, err := scanForm(rows)
		if err != nil {
			return nil, err
		}
		forms = append(forms, form)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return forms, nil
}

func scanForm(row pgx.Row) (models.Form, error) {
	var form models.Form
	err := row.Scan(
		&form.FormID,
		&form.UserID,
		&form.PatientID,
		&form.PatientName,
		&form.Question1Answer,
		&form.Question2Answer,
		&form.Question3Answer,
		&form.Question4Answer,
		&form.Question5AAnswer,
		&form.Question5BAnswer,
		&form.Question6AAnswer,
		&form.Question6BAnswer,
		&form.Question7AAnswer,
		&form.Question7BAnswer,
		&form.Question7CAnswer,
		&form.Question7DAnswer,
		&form.Question8AAnswer,
		&form.Question8BAnswer,
		&form.Question9AAnswer,
		&form.Question9BAnswer,
		&form.Question10AAnswer,
		&form.Question10BAnswer,
		&form.Question11AAnswer,
		&form.Question11BAnswer,
		&form.Question12AAnswer,
		&form.Question12BAnswer,
		&form.Question13AAnswer,
		&form.Question13BAnswer,
		&form.Question14AAnswer,
		&form.Question14BAnswer,
		&form.Question14CAnswer,
		&form.Question14DAnswer,
		&form.Question15AAnswer,
		&form.Question15BAnswer,
		&form.Question15CAnswer,
		&form.Question15DAnswer,
		&form.Question16AAnswer,
		&form.Question16BAnswer,
		&form.Question17AAnswer,
		&form.Question17BAnswer,
		&form.Question18AAnswer,
		&form.Question18BAnswer,
		&form.Question19AAnswer,
		&form.Question19BAnswer,
		&form.Question20AAnswer,
		&form.Question20BAnswer,
		&form.Timestamp,
		&form.Comment,
	)
	if err != nil {
		return models.Form{}, err
	}
	return form, nil
}

// HealthCheck allows callers to verify DB connectivity.
func (h *FormHandler) HealthCheck(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := h.db.Ping(ctx); err != nil {
		return err
	}
	return nil
}

// Close releases DB resources.
func (h *FormHandler) Close() {
	h.db.Close()
}

