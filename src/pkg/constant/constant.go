package constant

const (

	// Base Role Prefix
	BaseRole = "Digital.X.HUB"

	// Role Permissions
	RolePermissionUserRead        = "User.Read"
	RolePermissionAdminFullAccess = "Admin.FullAccess"
	RolePermissionSuper           = "Super"

	// Error Messages
	ErrInvalidInput          = "Invalid request body"
	ErrHighlightTitleTaken   = "highlight activity title was taken"
	ErrAppNotFoundOrNoChange = "application not found or no changes made"
	ErrSolutionIDRequired    = "solution ID is required"
	// ErrSolutionIDRequired         = "solution ID is required
	ErrSolutionNotFoundOrNoChange = "solution not found or no changes made"
	ErrTier1IDRequired            = "tier1 ID is required"
	ErrInvalidTier2IDsFormat      = "Invalid key tier2 ids format"
	ErrTier1NotFound              = "tier1 record not found"
	ErrNoFieldsToUpdate           = "no fields to update"
	ErrTier1NotFoundOrNoChange    = "tier1 not found or no changes made"
	ErrValidationFailed           = "Validation failed"

	// Success Messages
	MsgTier1DetailsUpdated = "Tier1 details updated successfully"

	// SQL Queries
	QueryByID                     = "id = ?"
	OrderAsc                      = `"order" ASC`
	OrderDesc                     = "\"order\" DESC"
	QueryAppAndBenefitByID        = "app_id = ? AND benefit_id = ?"
	QueryByAppID                  = "app_id = ?"
	QueryByAppAndSolutionID       = "app_id = ? AND solution_id = ?"
	QueryTier1Tier2ByID           = "tier1_id = ? AND tier2_id = ?"
	QueryByAppAndUnderlyingTechID = "app_id = ? AND underlying_technology_id = ?"

	// Where Clauses
	WhereAppIDAndTier1ID = "app_id = ? AND tier1_id = ?"
	WhereAppIDAndTier2ID = "app_id = ? AND tier2_id = ?"
	WhereAppIDAndTier3ID = "app_id = ? AND tier3_id = ?"

	MaxFileSize = int64(1 * 1024 * 1024 * 1024)
)

var (
	AllowedFileTypes = []string{
		"image/png", "image/jpg", "image/jpeg", "image/svg+xml",
		"text/plain", "text/xml", "text/plain; charset=utf-8", "text/xml; charset=utf-8",
	}
)
