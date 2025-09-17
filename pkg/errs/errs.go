package errs

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"github.com/natserract/mini-evv-logger/pkg/apiresponse"
	"github.com/natserract/mini-evv-logger/pkg/logger"
	"github.com/natserract/mini-evv-logger/pkg/sentryutil"
)

// AppError defines general error's throughout the system
type AppError error

var (
	ErrInvalidCredentials            AppError = errors.New("invalid_credentials")
	ErrServerError                   AppError = errors.New("server_error")
	ErrDomainError                   AppError = errors.New("domain_error")
	ErrAccessDenied                  AppError = errors.New("access_denied")
	ErrImageUpload                   AppError = errors.New("image_upload_failed")
	ErrInvalidRequest                AppError = errors.New("invalid_request")
	ErrMissingField                  AppError = errors.New("missing_field")
	ErrInvalidFormDataRequest        AppError = errors.New("invalid_form_data_request")
	ErrStrictPasswordPolicyViolation AppError = errors.New("password_policy_violation")
	ErrStrictUsernamePolicyViolation AppError = errors.New("username_policy_violation")
	ErrUnauthorized                  AppError = errors.New("unauthorized")
	ErrUserExists                    AppError = errors.New("user_exists")
	ErrIncorrectUsernamePassword     AppError = errors.New("incorrect_username_password")
	ErrIncorrectPassword             AppError = errors.New("incorrect_password")
	ErrDataNotFound                  AppError = errors.New("data_not_found")
	ErrCheckOutDateOutOfRange        AppError = errors.New("check_out_date_out_of_range")
	ErrUserNotFound                  AppError = errors.New("user_does_not_exist")
	ErrRoleNotFound                  AppError = errors.New("role_does_not_exist")
	ErrProjectNotFound               AppError = errors.New("project_does_not_exist")
	ErrPropertyNotFound              AppError = errors.New("property_does_not_exist")
	ErrPropertyNotActive                      = errors.New("property_not_active")
	ErrWrongPassword                 AppError = errors.New("password_does_not_match")
	ErrUpdatingAdmin                 AppError = errors.New("cannot_remove_admin")
	ErrUserDeactivated               AppError = errors.New("your_account_has_been_deactivated")
	ErrUserAlreadyDeactivated        AppError = errors.New("user_already_deactivated")
	ErrInvalidRole                   AppError = errors.New("invalid_role")
	ErrInvalidEmail                  AppError = errors.New("invalid_email")
	ErrPasswordNotUpdated            AppError = errors.New("default_password_not_updated")
	ErrOldPassword                   AppError = errors.New("old_and_new_passwords_can_not_be_same")
	ErrPaginationError               AppError = errors.New("pagination_error")
	ErrTimeInPast                             = errors.New("validation_time_in_past")
	ErrTimeTooFarInFuture                     = errors.New("time_too_far_in_future")
	ErrMemberNotFound                         = errors.New("member_not_found")
	ErrCustomerNotFound                       = errors.New("customer_not_found")
	ErrReservationNotFound                    = errors.New("reservation_not_found")
	ErrDataAlreadyExists                      = errors.New("data_already_exists")
	ErrVerificationTypeNotFound               = errors.New("verification_type_not_found")
	ErrCountryNotFound                        = errors.New("country_not_found")
	ErrPropertyAlreadyActive                  = errors.New("property_already_active")
	ErrCannotDeletePrimaryRoomType            = errors.New("cannot_delete_primary_room_type")
	ErrInvalidRatePlan                        = errors.New("invalid_rate_plan")
	ErrTooManyRequests                        = errors.New("Too many requests")
)

// ErrorDescriptions holds detailed error description for every AppError
var ErrorDescriptions = map[AppError]string{
	ErrServerError:                   "The server encountered an unexpected condition that prevented it from fulfilling the request",
	ErrInvalidCredentials:            "Invalid Credentials",
	ErrDomainError:                   "Domain error",
	ErrInvalidRequest:                "The request is missing a required parameter, includes an invalid parameter value, includes a parameter more than once, or is otherwise malformed",
	ErrInvalidFormDataRequest:        "Invalid Form Data Request",
	ErrAccessDenied:                  "Access Denied: You do not have permission to access this resource. Admin privileges are required.",
	ErrUnauthorized:                  "The user does not have requested authorization to access this resource",
	ErrUserExists:                    "This username is already assigned to another user",
	ErrUserNotFound:                  "This user does not exist",
	ErrStrictPasswordPolicyViolation: "Please ensure the password is atleast 8 characters long and atmost 16 characters long and has atleast 1 digit, 1 lowercase alphabet, 1 uppercase alphabet and 1 special character",
	ErrStrictUsernamePolicyViolation: "The username should be atleast 3 characters long and atmost 16 characters long.",
	ErrInvalidRole:                   "Role is invalid",
	ErrProjectNotFound:               "This project does not exist",
	ErrInvalidEmail:                  "Email address is invalid",
	ErrPasswordNotUpdated:            "Please update your default password",
	ErrOldPassword:                   "old and new passwords can't be same",
	ErrIncorrectUsernamePassword:     "Incorrect username or password",
	ErrPaginationError:               "Error pagination in request",
	ErrDataNotFound:                  "Error data not found",
	ErrPropertyNotFound:              "Error property not found",
	ErrTimeInPast:                    "The provided validation time is in the past. Please enter a future time.",
	ErrTimeTooFarInFuture:            "The specified time is too far in the future. Please enter a closer date and time.",
	ErrMemberNotFound:                "Member not found",
	ErrPropertyNotActive:             "Property not active",
	ErrCustomerNotFound:              "Customer not found",
	ErrReservationNotFound:           "Reservation not found",
	ErrDataAlreadyExists:             "Data already exists",
	ErrVerificationTypeNotFound:      "Verification type not found",
	ErrCountryNotFound:               "Country not found",
	ErrPropertyAlreadyActive:         "Property already active",
	ErrCannotDeletePrimaryRoomType:   "Cannot delete primary room type",
	ErrCheckOutDateOutOfRange:        "Check-out date cannot be more than 31 days from checkInDate",
	ErrTooManyRequests:               "You have sent too many requests in a given amount of time",
}

type HandleErrorParams struct {
	Log           logger.Logger
	ErrorMappings map[error]string
	EndpointName  string
}

func HandleErrorWithContext(
	c *app.RequestContext,
	err error,
	params *HandleErrorParams,
) {
	var errDescriptions = make(map[error]string)

	// Append common system errors
	for err, description := range ErrorDescriptions {
		errDescriptions[err] = description
	}

	if params != nil && params.ErrorMappings != nil {
		for err, description := range params.ErrorMappings {
			errDescriptions[err] = description
		}
	}

	// Check error relation
	for mappedErr, _ := range errDescriptions {
		if errors.Is(err, mappedErr) {
			if params != nil && params.Log != nil {
				endpointName := params.EndpointName
				if params.EndpointName == "" {
					params.EndpointName = "httpRequest"
				}

				params.Log.Errorf(fmt.Sprintf("[%s_handler.Send] err: %v", endpointName, err))
			}

			c.JSON(http.StatusBadRequest, apiresponse.ErrResponse{
				Code:    ErrInvalidRequest.Error(),
				Status:  consts.StatusBadRequest,
				Message: err.Error(),
			})

			return
		}
	}

	// Handle unknown errors
	if params != nil && params.Log != nil {
		endpointName := params.EndpointName
		if params.EndpointName == "" {
			params.EndpointName = "httpRequest"
		}

		params.Log.Errorf(fmt.Sprintf("[%s_handler.Send] err: %v", endpointName, err))
	}
	sentryutil.SentryErrorWithContext(err, c)

	c.JSON(http.StatusInternalServerError, apiresponse.ErrResponse{
		Code:    ErrServerError.Error(),
		Status:  http.StatusInternalServerError,
		Message: ErrorDescriptions[ErrServerError],
	})
	return
}

// ConcatenateMaps takes multiple map[error]string and combines them into one.
func ConcatenateMaps(maps ...map[error]string) map[error]string {
	combined := make(map[error]string)

	for _, m := range maps {
		for key, value := range m {
			combined[key] = value
		}
	}

	return combined
}
