package models

const (
	ItemTypeDocument = "document"
	ItemTypeWarranty = "warranty"

	ItemStatusActive   = "active"
	ItemStatusArchived = "archived"

	ComputedStatusActive       = "active"
	ComputedStatusExpiringSoon = "expiring_soon"
	ComputedStatusExpired      = "expired"
	ComputedStatusNoExpiry     = "no_expiry"
	ComputedStatusArchived     = "archived"

	StorageBackendGDrive = "gdrive"
	StorageBackendLocal  = "local"
)

type User struct {
	ID           string `json:"id"`
	Username     string `json:"username"`
	PasswordHash string `json:"-"`
	CreatedAt    string `json:"createdAt"`
}

type Category struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	ItemType  string `json:"itemType"`
	Color     string `json:"color"`
	Icon      string `json:"icon"`
	ItemCount int    `json:"itemCount,omitempty"`
	CreatedAt string `json:"createdAt"`
}

type Tag struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	ItemCount int    `json:"itemCount,omitempty"`
}

type Attachment struct {
	ID               string `json:"id"`
	ItemID           string `json:"itemId"`
	FileName         string `json:"fileName"`
	MimeType         string `json:"mimeType"`
	SizeBytes        int64  `json:"sizeBytes"`
	StorageBackend   string `json:"storageBackend"`
	DriveFileID      string `json:"driveFileId,omitempty"`
	DriveWebViewLink string `json:"driveWebViewLink,omitempty"`
	LocalPath        string `json:"-"`
	CreatedAt        string `json:"createdAt"`
}

type ItemRef struct {
	ID        string  `json:"id"`
	Title     string  `json:"title"`
	Type      string  `json:"type"`
	Status    string  `json:"status"`
	ExpiresAt *string `json:"expiresAt,omitempty"`
	CreatedAt string  `json:"createdAt"`
}

type Item struct {
	ID                     string       `json:"id"`
	Type                   string       `json:"type"`
	Title                  string       `json:"title"`
	CategoryID             *string      `json:"categoryId,omitempty"`
	Category               *Category    `json:"category,omitempty"`
	Status                 string       `json:"status"`
	ExpiresAt              *string      `json:"expiresAt,omitempty"`
	WarningDays            []int        `json:"warningDays,omitempty"`
	Notes                  string       `json:"notes"`
	Issuer                 string       `json:"issuer,omitempty"`
	DocNumber              string       `json:"docNumber,omitempty"`
	IssuedAt               *string      `json:"issuedAt,omitempty"`
	RenewalURL             string       `json:"renewalUrl,omitempty"`
	Brand                  string       `json:"brand,omitempty"`
	SerialNumber           string       `json:"serialNumber,omitempty"`
	Vendor                 string       `json:"vendor,omitempty"`
	PurchasedAt            *string      `json:"purchasedAt,omitempty"`
	WarrantyMonths         *int         `json:"warrantyMonths,omitempty"`
	PurchasePriceCents     *int64       `json:"purchasePriceCents,omitempty"`
	Currency               string       `json:"currency,omitempty"`
	RenewedFromID          *string      `json:"renewedFromId,omitempty"`
	RenewedFrom            *ItemRef     `json:"renewedFrom,omitempty"`
	RenewedBy              *ItemRef     `json:"renewedBy,omitempty"`
	Tags                   []Tag        `json:"tags"`
	Attachments            []Attachment `json:"attachments"`
	AttachmentCount        int          `json:"attachmentCount"`
	ComputedStatus         string       `json:"computedStatus"`
	DaysRemaining          *int         `json:"daysRemaining,omitempty"`
	EffectiveWarningDays   []int        `json:"effectiveWarningDays"`
	ActiveWarningThreshold *int         `json:"activeWarningThreshold,omitempty"`
	CreatedAt              string       `json:"createdAt"`
	UpdatedAt              string       `json:"updatedAt"`
}

type AppSettings struct {
	DefaultWarningDays []int  `json:"defaultWarningDays"`
	DefaultCurrency    string `json:"defaultCurrency"`
	Timezone           string `json:"timezone"`
}

type GDriveStatus struct {
	Configured        bool   `json:"configured"`
	Connected         bool   `json:"connected"`
	Email             string `json:"email,omitempty"`
	FolderID          string `json:"folderId,omitempty"`
	FolderLink        string `json:"folderLink,omitempty"`
	LocalPendingCount int    `json:"localPendingCount"`
}

type DashboardSummary struct {
	TotalActive     int `json:"totalActive"`
	DocumentsActive int `json:"documentsActive"`
	WarrantiesActive int `json:"warrantiesActive"`
	ExpiringSoon    int `json:"expiringSoon"`
	Expired         int `json:"expired"`
	NoExpiry        int `json:"noExpiry"`
	Archived        int `json:"archived"`
}

type DashboardResponse struct {
	Summary      DashboardSummary `json:"summary"`
	GDrive       GDriveStatus     `json:"gdrive"`
	Expired      []Item           `json:"expired"`
	ExpiringSoon []Item           `json:"expiringSoon"`
	Upcoming     []Item           `json:"upcoming"`
}
