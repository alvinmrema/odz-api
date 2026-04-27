package purchases

type CreatePurchaseRequestRequest struct {
	PhoneNumber string `json:"phone_number" validate:"required,min=10,max=20"`
	MNO         MNO    `json:"mno" validate:"required,oneof=vodacom airtel yas halotel"`
}
