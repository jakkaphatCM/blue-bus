package requestForm

import "encoding/json"

// CatalogueAdminListQuery is the query of GET /api/v1/admin/stations and
// /routes. Documentation only: the usecase validates it.
type CatalogueAdminListQuery struct {
	Q      string `query:"q" description:"Trimmed, at most 100 characters; matched anywhere in the station names (Thai, English) and province"`
	Status string `query:"status" description:"active or inactive; empty lists both" enums:"active,inactive"`
}

// StationPath is a station in a path.
type StationPath struct {
	StationID string `path:"stationId" description:"Station public ID"`
}

// RoutePath is a route in a path.
type RoutePath struct {
	RouteID string `path:"routeId" description:"Route public ID"`
}

// NullableString is a JSON field that tells absent, null and a string apart:
// Set is false when the key is absent, Value is nil for null.
type NullableString struct {
	Set   bool
	Value *string
}

func (n *NullableString) UnmarshalJSON(b []byte) error {
	n.Set = true
	if string(b) == "null" {
		n.Value = nil
		return nil
	}
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return err
	}
	n.Value = &s
	return nil
}

// JSONSchemaBytes documents the field as a nullable string.
func (NullableString) JSONSchemaBytes() ([]byte, error) {
	return []byte(`{"type":["string","null"]}`), nil
}

// CreateStationRequest creates a station. Shape only: the usecase trims and
// validates every value, so all bad fields come back at once.
type CreateStationRequest struct {
	NameTh   string  `json:"nameTh" example:"หมอชิต 2" description:"1 to 100 characters"`
	NameEn   *string `json:"nameEn,omitempty" example:"Mo Chit 2" description:"Optional, 1 to 100 characters"`
	Province string  `json:"province" example:"กรุงเทพมหานคร" description:"One of the 77 provinces, in Thai"`
	Address  string  `json:"address" example:"999 ถนนกำแพงเพชร 2 แขวงจตุจักร เขตจตุจักร" description:"1 to 500 characters"`
}

// UpdateStationRequest edits a station: an absent field is kept. nameEn null
// clears the English name.
type UpdateStationRequest struct {
	StationID string `json:"-" path:"stationId" description:"Station public ID"`

	NameTh   *string        `json:"nameTh,omitempty" example:"หมอชิต 2"`
	NameEn   NullableString `json:"nameEn" description:"Absent keeps it, null clears it, a string sets it"`
	Province *string        `json:"province,omitempty" example:"กรุงเทพมหานคร"`
	Address  *string        `json:"address,omitempty"`
}

// CreateRouteRequest creates a route; createReverse also creates the
// opposite direction when it does not exist yet.
type CreateRouteRequest struct {
	OriginID      string `json:"originId" description:"Station public ID"`
	DestinationID string `json:"destinationId" description:"Station public ID, not the origin"`
	CreateReverse bool   `json:"createReverse"`
}

// UpdateRouteRequest changes a route's stations.
type UpdateRouteRequest struct {
	RouteID string `json:"-" path:"routeId" description:"Route public ID"`

	OriginID      string `json:"originId" description:"Station public ID"`
	DestinationID string `json:"destinationId" description:"Station public ID, not the origin"`
}

// BusPath is a bus in a path.
type BusPath struct {
	BusID string `path:"busId" description:"Bus public ID"`
}

// BusImagePath is a bus image in a path.
type BusImagePath struct {
	BusID   string `path:"busId" description:"Bus public ID"`
	ImageID string `path:"imageId" description:"Bus image public ID"`
}

// BusImageUploadBody declares the file the browser is about to upload.
type BusImageUploadBody struct {
	BusID string `json:"-" path:"busId" description:"Bus public ID"`

	ContentType    string  `json:"contentType" enums:"image/jpeg,image/png,image/webp" example:"image/jpeg"`
	Size           int64   `json:"size" description:"File size in bytes, 1 to 5242880" example:"350000"`
	ReplaceImageID *string `json:"replaceImageId" description:"Public ID of the bus image this upload replaces; null adds a new one"`
}

// BusImageAttachBody names a finished upload.
type BusImageAttachBody struct {
	BusID string `json:"-" path:"busId" description:"Bus public ID"`

	UploadID       string  `json:"uploadId" description:"uploadId from the presign answer"`
	ReplaceImageID *string `json:"replaceImageId" description:"Public ID of the bus image to replace in place; null adds a new one"`
}

// BusCreateBody creates a bus. Shape only: the usecase normalizes the plate
// and validates every value, so all bad fields come back at once.
type BusCreateBody struct {
	Plate    string `json:"plate" example:"11-1101 กรุงเทพมหานคร" description:"Normalized by the API; 1 to 50 characters, unique"`
	Type     string `json:"type" enums:"standard,vip" example:"vip"`
	Layout   string `json:"layout" enums:"2-2,2-1" example:"2-2"`
	RowCount int    `json:"rowCount" example:"10" description:"1 to 15 seat rows"`
}

// BusPatchBody edits a bus: an absent field is kept.
type BusPatchBody struct {
	BusID string `json:"-" path:"busId" description:"Bus public ID"`

	Plate    *string `json:"plate,omitempty" example:"11-1101 กรุงเทพมหานคร"`
	Type     *string `json:"type,omitempty" enums:"standard,vip"`
	Layout   *string `json:"layout,omitempty" enums:"2-2,2-1"`
	RowCount *int    `json:"rowCount,omitempty" description:"1 to 15 seat rows"`

	ShowImages *bool `json:"showImages,omitempty" description:"Show the bus images to customers; works on an inactive or layout-locked bus"`
}
