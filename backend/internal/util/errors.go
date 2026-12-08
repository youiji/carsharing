package util

import (
	"fmt"
	"net/http"
)

type AppError struct {
	Status  int
	Code    string
	Message string
	Details map[string]string
}

func (e *AppError) Error() string {
	return fmt.Sprintf("%d %s: %s", e.Status, e.Code, e.Message)
}

func (e *AppError) WithDetails(details map[string]string) *AppError {
	c := *e
	c.Details = details
	return &c
}

func (e *AppError) WithMessage(msg string) *AppError {
	c := *e
	c.Message = msg
	return &c
}

func newErr(status int, code, msg string) *AppError {
	return &AppError{Status: status, Code: code, Message: msg}
}

var (
	ErrValidation          = newErr(http.StatusBadRequest, "validation_error", "Некорректные данные запроса")
	ErrUnauthorized        = newErr(http.StatusUnauthorized, "unauthorized", "Требуется вход в систему")
	ErrForbidden           = newErr(http.StatusForbidden, "forbidden", "Недостаточно прав")
	ErrNotFound            = newErr(http.StatusNotFound, "not_found", "Объект не найден")
	ErrInternal            = newErr(http.StatusInternalServerError, "internal_error", "Внутренняя ошибка сервера")
	ErrEmailTaken          = newErr(http.StatusConflict, "email_taken", "Email уже занят")
	ErrLicenseTaken        = newErr(http.StatusConflict, "license_taken", "Водительское удостоверение уже зарегистрировано")
	ErrInvalidCredentials  = newErr(http.StatusUnauthorized, "invalid_credentials", "Неверный email или пароль")
	ErrWrongPassword       = newErr(http.StatusBadRequest, "wrong_password", "Неверный текущий пароль при смене пароля")
	ErrLicenseRequired     = newErr(http.StatusForbidden, "license_required", "У клиента не заполнено водительское удостоверение")
	ErrCarUnavailable      = newErr(http.StatusConflict, "car_unavailable", "Автомобиль нельзя забронировать")
	ErrUserHasActiveRental = newErr(http.StatusConflict, "user_has_active_rental", "У пользователя есть бронирование или активная аренда")
	ErrInvalidTransition   = newErr(http.StatusConflict, "invalid_status_transition", "Недопустимая смена статуса")
	ErrBookingExpired      = newErr(http.StatusConflict, "booking_expired", "Срок бронирования истёк: бронирование отменено, списано ожидание")
	ErrMethodNotAllowed    = newErr(http.StatusMethodNotAllowed, "method_not_allowed", "Метод не поддерживается")
	ErrPlateTaken          = newErr(http.StatusConflict, "plate_taken", "Гос. номером уже есть в системе")
	ErrNameTaken           = newErr(http.StatusConflict, "name_taken", "Тариф с таким названием уже есть")
	ErrHasRelatedRecords   = newErr(http.StatusConflict, "has_related_records", "Нельзя удалить объект, на который ссылаются другие записи")
	ErrConflict            = newErr(http.StatusConflict, "conflict", "Конфликт данных")
	ErrCannotChangeOwnRole = newErr(http.StatusForbidden, "cannot_change_own_role", "Нельзя изменить собственную роль")
	ErrCannotDeleteSelf    = newErr(http.StatusForbidden, "cannot_delete_self", "Нельзя удалить собственную учётную запись")
	ErrTooManyAttempts     = newErr(http.StatusTooManyRequests, "too_many_attempts", "Слишком много попыток входа. Попробуйте позже")
)
