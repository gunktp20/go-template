package config

var ValidationMessages = map[string]string{
	"required":           "is required",
	"email":              "must be a valid email",
	"min":                "must be at least {param}",
	"max":                "cannot exceed {param}",
	"required_not_empty": "is required and cannot be empty",
}

// var ValidationMessages = map[string]string{
// 	"required": "{field} is required",
// 	"email":    "{field} must be a valid email",
// 	"min":      "{field} must be at least {param}",
// 	"max":      "{field} cannot exceed {param}",
// }
