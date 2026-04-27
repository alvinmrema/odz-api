package adminbetslips

type SettleLegRequest struct {
	ResultStatus ResultStatus `json:"result_status" validate:"required,oneof=pending won lost void"`
}
