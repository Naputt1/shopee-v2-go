package goshopee

type AvailableDate struct {
	Date                  string              `json:"date"`                     // [Required] <p>Warehouse-local date (YYYY-MM-DD), using the returned time zone.</p>
	AvailableTimeSlotList []AvailableTimeSlot `json:"available_time_slot_list"` // [Required] <p>Selectable inbound starts. Pass request_inbound_time unchanged to creation; no end time. Daily quota uses warehouse-local midnight.</p>
}
type AvailablePickupAddress struct {
	Country         string `json:"country"`           // [Required] <p>Country.</p>
	Province        string `json:"province"`          // [Required] <p>Province or state.</p>
	City            string `json:"city"`              // [Required] <p>City.</p>
	District        string `json:"district"`          // [Required] <p>District.</p>
	SubDistrict     string `json:"sub_district"`      // [Required] <p>Subdistrict.</p>
	DetailAddress   string `json:"detail_address"`    // [Required] <p>Address detail.</p>
	ContactName     string `json:"contact_name"`      // [Required] <p>Contact name.</p>
	ContactPhone    string `json:"contact_phone"`     // [Required] <p>Contact phone number; the sample is illustrative.</p>
	Zipcode         string `json:"zipcode"`           // [Required] <p>Postal code.</p>
	PickupAddressId string `json:"pickup_address_id"` // [Required] <p>Encoded pickup address ID; may be omitted, including for historical requests.</p>
}
type AvailableShippingChannel struct {
	ShippingChannelId   int64  `json:"shipping_channel_id"`   // [Required] <p>Official CB shipping channel ID.</p>
	ShippingChannelName string `json:"shipping_channel_name"` // [Required] <p>Official CB shipping channel display name.</p>
}
type AvailableTimeSlot struct {
	RequestInboundTime int64 `json:"request_inbound_time"` // [Required] <p>Selectable/recommended inbound start, in Unix seconds. Copy to local_shipping.dropoff_info.request_inbound_time; no end time required.</p>
	RemainingQuota     int64 `json:"remaining_quota"`      // [Required] <p>Remaining business quota, returned only when the SC display switch is on. Uses slot balance, or daily balance for daily options. Not inventory or additional SKU units; lookup reserves nothing.</p>
}
type BasicInfo struct {
	InboundRequestId           string   `json:"inbound_request_id"`            // [Required] <p>Inbound request identifier.</p>
	InboundRequestStatus       string   `json:"inbound_request_status"`        // [Required] <p>IR status: PENDING_APPROVAL, PENDING_SELLER_APPROVAL, PENDING_SHIPMENT_INFO, APPROVED, READY_TO_INBOUND, INBOUND_IN_PROGRESS, PARTIAL_INBOUND, CLOSED, COMPLETED, REJECTED, CANCELLED, EXPIRED. Unmapped values return UNKNOWN.</p>
	IsCancelling               bool     `json:"is_cancelling"`                 // [Required] <p>True while asynchronous cancellation runs; IR status may remain unchanged.</p>
	WarehouseId                string   `json:"warehouse_id"`                  // [Required] <p>Warehouse identifier.</p>
	ShippingMethod             string   `json:"shipping_method"`               // [Required] <p>Shipping method: DROPOFF, PICKUP or DELAY_ARRANGE_SHIPMENT.</p>
	CreationSource             string   `json:"creation_source"`               // [Required] <p>Creation source: SELLER, SHOPEE or WMS.</p>
	RequestInboundTime         int64    `json:"request_inbound_time"`          // [Required] <p>Requested inbound slot start, in Unix seconds.</p>
	ApprovedInboundTime        int64    `json:"approved_inbound_time"`         // [Required] <p>Approved inbound time, in Unix seconds; 0 if unset.</p>
	RequestPickupTime          int64    `json:"request_pickup_time"`           // [Required] <p>Requested pickup time, in Unix seconds; 0 if inapplicable.</p>
	ApprovedPickupTime         int64    `json:"approved_pickup_time"`          // [Required] <p>Approved pickup time, in Unix seconds; 0 if unset.</p>
	CreatedTime                int64    `json:"created_time"`                  // [Required] <p>Creation time, in Unix seconds.</p>
	UpdatedTime                int64    `json:"updated_time"`                  // [Required] <p>Last update time, in Unix seconds.</p>
	SellerRemark               string   `json:"seller_remark"`                 // [Required] <p>Saved seller remark; empty if absent. Creation accepts no top-level seller remark.</p>
	CancelOrRejectReason       string   `json:"cancel_or_reject_reason"`       // [Required] <p>Reason for REJECTED or CANCELLED; empty for other statuses or if unrecorded.</p>
	IsCrossDock                bool     `json:"is_cross_dock"`                 // [Required] <p>Whether an associated inbound order uses cross-dock fulfillment.</p>
	DestinationWarehouseIdList []string `json:"destination_warehouse_id_list"` // [Required] <p>Destination warehouse IDs for cross-dock fulfillment.</p>
	CbShippingMethod           string   `json:"cb_shipping_method"`            // [Required] <p>SELF = SC Self Shipment (seller-arranged); SLS_OFFICIAL = SC SLS Official B2B Shipping Service. Select an available value from current creation rules.</p>
	ShippingChannelId          int64    `json:"shipping_channel_id"`           // [Required] <p>Official CB shipping channel ID; may be omitted.</p>
	ShippingChannelName        string   `json:"shipping_channel_name"`         // [Required] <p>Official CB shipping channel display name; may be omitted.</p>
	ShopeeRemark               string   `json:"shopee_remark"`                 // [Required] <p>Current-status Shopee remark. Always returned; empty if unrecorded.</p>
}
type CancelInboundRequestRequest struct {
	InboundRequestId string `json:"inbound_request_id"` // [Required] <p>One accessible IR ID; up to 64 bytes.</p>
	WarehouseRegion  string `json:"warehouse_region"`   // [Required] <p>FBS enrollment region of the shop.</p>
}
type CancelInboundRequestResponse struct {
	BaseResponse                                  // Common response fields
	Response     CancelInboundRequestResponseData `json:"response"` // Response data
}
type CancelInboundRequestResponseData struct {
	InboundRequestId string `json:"inbound_request_id"` // [Required] <p>Inbound request identifier.</p>
	CancelStatus     string `json:"cancel_status"`      // [Required] <p>CANCELLED: complete. CANCELLING: accepted and processing; check completion with get_inbound_request_detail.</p>
}
type Carton struct {
	Length  *float64 `json:"length,omitempty"`   // [Optional] <p>Required if dimensions_required=true; in length_unit, max 2 decimal places.</p>
	Width   *float64 `json:"width,omitempty"`    // [Optional] <p>Required if dimensions_required=true; in length_unit, max 2 decimal places.</p>
	Height  *float64 `json:"height,omitempty"`   // [Optional] <p>Required if dimensions_required=true; in length_unit, max 2 decimal places.</p>
	Weight  *float64 `json:"weight,omitempty"`   // [Optional] <p>Required if weight_required=true; in weight_unit, max 3 decimal places.</p>
	SkuList []Sku    `json:"sku_list,omitempty"` // [Optional] <p>Required if item_declaration_required=true.</p>
}
type CartonConstraints struct {
	LengthUnit              string  `json:"length_unit"`                // [Required] <p>Unit for carton length, width and height.</p>
	WeightUnit              string  `json:"weight_unit"`                // [Required] <p>Unit for carton weight.</p>
	DimensionsRequired      bool    `json:"dimensions_required"`        // [Required] <p>Whether carton length, width and height are required.</p>
	WeightRequired          bool    `json:"weight_required"`            // [Required] <p>Whether carton weight is required.</p>
	ItemDeclarationRequired bool    `json:"item_declaration_required"`  // [Required] <p>Whether each carton must declare SKU quantities.</p>
	AllowMixedSkus          bool    `json:"allow_mixed_skus"`           // [Required] <p>Whether a carton may mix SKUs.</p>
	SkuPriceRequired        bool    `json:"sku_price_required"`         // [Required] <p>Whether carton SKUs need a configured price.</p>
	MaxCartonCount          int64   `json:"max_carton_count"`           // [Required] <p>Maximum cartons per IR.</p>
	MaxLength               float64 `json:"max_length"`                 // [Required] <p>Maximum carton length, in length_unit; null means unlimited.</p>
	MaxWidth                float64 `json:"max_width"`                  // [Required] <p>Maximum carton width, in length_unit; null means unlimited.</p>
	MaxHeight               float64 `json:"max_height"`                 // [Required] <p>Maximum carton height, in length_unit; null means unlimited.</p>
	MaxWeight               float64 `json:"max_weight"`                 // [Required] <p>Maximum carton weight, in weight_unit; null means unlimited.</p>
	MaxSkuCountPerCarton    int64   `json:"max_sku_count_per_carton"`   // [Required] <p>Maximum SKUs per carton; null means unlimited.</p>
	MaxQtyPerCarton         int64   `json:"max_qty_per_carton"`         // [Required] <p>Maximum total quantity per carton; null means unlimited.</p>
	MaxGoodsValuePerCarton  float64 `json:"max_goods_value_per_carton"` // [Required] <p>Effective carton goods-value limit for this shipping method, in currency; null means disabled.</p>
	Currency                string  `json:"currency"`                   // [Required] <p>Currency of the carton goods-value limit; may be null.</p>
}
type CbRules struct {
	AvailableCbShippingMethodList []string                   `json:"available_cb_shipping_method_list"` // [Required] <p>SELF = SC Self Shipment (seller-arranged); SLS_OFFICIAL = SC SLS Official B2B Shipping Service. Select an available value from current creation rules.</p>
	DefaultCbShippingMethod       string                     `json:"default_cb_shipping_method"`        // [Required] <p>SELF = SC Self Shipment (seller-arranged); SLS_OFFICIAL = SC SLS Official B2B Shipping Service. Select an available value from current creation rules.</p>
	AvailableShippingChannelList  []AvailableShippingChannel `json:"available_shipping_channel_list"`   // [Required] <p>Available official CB shipping channels.</p>
	ProductDeclaredPriceRequired  bool                       `json:"product_declared_price_required"`   // [Required] <p>Whether SLS_OFFICIAL requires product_declared_price for each SKU in the applicable warehouse region.</p>
	CnExportDeclaredPriceRequired bool                       `json:"cn_export_declared_price_required"` // [Required] <p>Whether SLS_OFFICIAL requires cn_export_declared_price for each SKU.</p>
}
type CbShipping struct {
	CbShippingMethod  *string `json:"cb_shipping_method,omitempty"`  // [Optional] <p>SELF = SC Self Shipment (seller-arranged); SLS_OFFICIAL = SC SLS Official B2B Shipping Service. Select an available value from current creation rules.</p>
	ShippingChannelId *int64  `json:"shipping_channel_id,omitempty"` // [Optional] <p>Required for SLS_OFFICIAL; select from cb_rules.available_shipping_channel_list.</p>
}
type CreateInboundRequestRequest struct {
	AllowDelistedSku *bool          `json:"allow_delisted_sku,omitempty"` // [Optional] <p>Allow otherwise-eligible delisted SKUs. Default false; all other validation still applies.</p>
	CbShipping       *CbShipping    `json:"cb_shipping,omitempty"`        // [Optional] <p>Required for CB; omit local_shipping. No Local cartons or booking dates.</p>
	ClientRequestId  string         `json:"client_request_id"`            // [Required] <p>Seller-scoped idempotency key: 1–64 bytes after trimming. Retry with the same key and unchanged request.</p>
	LocalShipping    *LocalShipping `json:"local_shipping,omitempty"`     // [Optional] <p>Required for LOCAL; omit cb_shipping. Local BR creation is unsupported.</p>
	SkuList          []RequestSku   `json:"sku_list"`                     // [Required] <p>Requested SKUs; count/total quantity must meet request_limit.</p>
	WarehouseId      string         `json:"warehouse_id"`                 // [Required] <p>Warehouse ID from get_inbound_warehouse_list.</p>
	WarehouseRegion  string         `json:"warehouse_region"`             // [Required] <p>FBS enrollment region of the shop.</p>
}
type CreateInboundRequestResponse struct {
	BaseResponse                                  // Common response fields
	Response     CreateInboundRequestResponseData `json:"response"` // Response data
}
type CreateInboundRequestResponseData struct {
	ClientRequestId  string      `json:"client_request_id"`  // [Required] <p>Seller-scoped idempotency key supplied by the caller.</p>
	InboundRequestId string      `json:"inbound_request_id"` // [Required] <p>Inbound request identifier.</p>
	FailedSkuList    []FailedSku `json:"failed_sku_list"`    // [Required] <p>SKU-validation failures only, not success. Contains per-SKU errors, including sku_deleted, sku_exiting and sku_not_nominated.</p>
	MinInboundTime   int64       `json:"min_inbound_time"`   // [Required] <p>Present only when the requested inbound time is too early. Use this minimum when rebooking.</p>
}
type DropoffInfo struct {
	RequestInboundTime *int64 `json:"request_inbound_time,omitempty"` // [Optional] <p>DROPOFF required: request_inbound_time from get_inbound_time_slot_list, in Unix seconds. No end time is accepted or synthesized.</p>
}
type DropoffRules struct {
	CartonRequired    bool               `json:"carton_required"`    // [Required] <p>Whether current rules require non-empty local_shipping.carton_list at creation. False means optional; returned carton_constraints still apply to every supplied carton.</p>
	CartonConstraints *CartonConstraints `json:"carton_constraints"` // [Required] <p>Effective constraints for this shipping method, returned even if carton_required=false. Every supplied carton must comply; a null upper limit is disabled.</p>
}
type DropoffSchedule struct {
	AvailableDateList []AvailableDate `json:"available_date_list"` // [Required] <p>Available warehouse-local drop-off dates in the current booking window.</p>
	Recommended       *Recommended    `json:"recommended"`         // [Required] <p>Optional recommendation from current selectable options; copy its timestamp to the corresponding creation field. Omitted if unavailable.</p>
}
type FailedSku struct {
	WarehouseSkuId string           `json:"warehouse_sku_id"` // [Required] <p>Warehouse SKU ID (MTSKU ID / mtsku_id).</p>
	ErrorList      []FailedSkuError `json:"error_list"`       // [Required] <p>Errors for this SKU.</p>
}
type FailedSkuError struct {
	Error   string `json:"error"`   // [Required] <p>SKU validation error code.</p>
	Message string `json:"message"` // [Required] <p>SKU validation error details.</p>
}
type GeneralRules struct {
	CanCreate        bool           `json:"can_create"`         // [Required] <p>Whether enrollment rules allow creation; feature switches and submission validation still apply.</p>
	BlockReason      string         `json:"block_reason"`       // [Required] <p>Business reason creation is blocked; empty if not blocked.</p>
	RequestLimit     *RequestLimit  `json:"request_limit"`      // [Required] <p>Current per-IR SKU-count and total-quantity limits.</p>
	SupportedVasList []SupportedVas `json:"supported_vas_list"` // [Required] <p>Value-added services supported for the seller.</p>
}
type GetInboundCandidateSkuListRequest struct {
	PageNo             *int64  `json:"page_no,omitempty" url:"page_no,omitempty"`                             // [Optional] <p>Product page number. Default 1.</p>
	PageSize           *int64  `json:"page_size,omitempty" url:"page_size,omitempty"`                         // [Optional] <p>Products per page. Default 20; max 100.</p>
	WarehouseId        string  `json:"warehouse_id" url:"warehouse_id"`                                       // [Required] <p>Available inbound warehouse ID.</p>
	WarehouseRegion    string  `json:"warehouse_region" url:"warehouse_region"`                               // [Required] <p>FBS enrollment region of the shop.</p>
	WarehouseSkuIdList *string `json:"warehouse_sku_id_list,omitempty" url:"warehouse_sku_id_list,omitempty"` // [Optional] <p>Comma-separated warehouse SKU IDs (MTSKU ID / mtsku_id); max 50.</p>
}
type GetInboundCandidateSkuListResponse struct {
	BaseResponse                                        // Common response fields
	Response     GetInboundCandidateSkuListResponseData `json:"response"` // Response data
}
type GetInboundCandidateSkuListResponseData struct {
	TotalCount int64                                        `json:"total_count"` // [Required] <p>Total matching products, not SKU models.</p>
	PageNo     int64                                        `json:"page_no"`     // [Required] <p>Current page number, starting at 1.</p>
	ItemList   []GetInboundCandidateSkuListResponseDataItem `json:"item_list"`   // [Required] <p>Products grouped by warehouse item.</p>
}
type GetInboundCandidateSkuListResponseDataItem struct {
	WarehouseItemId string                                            `json:"warehouse_item_id"` // [Required] <p>Warehouse item identifier.</p>
	ItemName        string                                            `json:"item_name"`         // [Required] <p>Product display name.</p>
	ModelList       []GetInboundCandidateSkuListResponseDataItemModel `json:"model_list"`        // [Required] <p>Warehouse SKU models for this product.</p>
}
type GetInboundCandidateSkuListResponseDataItemModel struct {
	WarehouseSkuId        string    `json:"warehouse_sku_id"`        // [Required] <p>Warehouse SKU ID (MTSKU ID / mtsku_id).</p>
	ModelName             string    `json:"model_name"`              // [Required] <p>Model display name.</p>
	ShopSkuList           []ShopSku `json:"shop_sku_list"`           // [Required] <p>Shop SKU mappings visible to the authorized shop.</p>
	SellingType           string    `json:"selling_type"`            // [Required] <p>Selling unit: CARTON, PACK, PCS or UNKNOWN.</p>
	IsAvailable           bool      `json:"is_available"`            // [Required] <p>Current SKU inbound eligibility; revalidated at submission.</p>
	UnavailableReasonList []string  `json:"unavailable_reason_list"` // [Required] <p>Unavailability reasons: DIMENSION_MISSING, NO_USABLE_WAREHOUSE, ONLY_OTHER_WAREHOUSE, TAX_BLOCKED, LABEL_BLACKLISTED, BARCODE_DUPLICATE, OUTER_PACKAGE_UNCONFIRMED, MISSING_PRICE, DELISTED, DELETED, EXITING, NOT_NOMINATED, UNKNOWN. Tolerate new values.</p>
	DefaultVasList        []Vas     `json:"default_vas_list"`        // [Required] <p>Default VAS configured for this SKU.</p>
}
type GetInboundCreationRulesRequest struct {
	WarehouseId     string `json:"warehouse_id" url:"warehouse_id"`         // [Required] <p>Required warehouse ID from get_inbound_warehouse_list.</p>
	WarehouseRegion string `json:"warehouse_region" url:"warehouse_region"` // [Required] <p>FBS enrollment region of the shop.</p>
}
type GetInboundCreationRulesResponse struct {
	BaseResponse                                     // Common response fields
	Response     GetInboundCreationRulesResponseData `json:"response"` // Response data
}
type GetInboundCreationRulesResponseData struct {
	WarehouseId  string        `json:"warehouse_id"`  // [Required] <p>Warehouse identifier.</p>
	SellerType   string        `json:"seller_type"`   // [Required] <p>Authorized shop seller type: LOCAL or CB.</p>
	GeneralRules *GeneralRules `json:"general_rules"` // [Required] <p>Common creation eligibility and request limits.</p>
	LocalRules   *LocalRules   `json:"local_rules"`   // [Required] <p>LOCAL shops only; cb_rules is omitted.</p>
	CbRules      *CbRules      `json:"cb_rules"`      // [Required] <p>CB shops only; local_rules is omitted.</p>
}
type GetInboundRequestDetailRequest struct {
	InboundRequestId       string  `json:"inbound_request_id" url:"inbound_request_id"`                                 // [Required] <p>One accessible IR ID; up to 64 bytes.</p>
	ResponseOptionalFields *string `json:"response_optional_fields,omitempty" url:"response_optional_fields,omitempty"` // [Optional] <p>Comma-separated optional sections: warehouse_qty, inbound_request_status_history, shopee_remark_list, pickup_address_snapshot, operation_info. Omitted/empty, none or [] skips all optional sections. operation_info currently returns can_cancel and invokes eligibility checks only when selected; logistics checks may add latency. basic_info.shopee_remark is always returned. Access requires matching seller/region and an IR SKU-index association with the authorized shop, consistent with list scope.</p>
	WarehouseRegion        string  `json:"warehouse_region" url:"warehouse_region"`                                     // [Required] <p>FBS enrollment region of the shop.</p>
}
type GetInboundRequestDetailResponse struct {
	BaseResponse                                     // Common response fields
	Response     GetInboundRequestDetailResponseData `json:"response"` // Response data
}
type GetInboundRequestDetailResponseData struct {
	BasicInfo                   *BasicInfo                    `json:"basic_info"`                     // [Required] <p>Basic IR information.</p>
	QtySummary                  *QtySummary                   `json:"qty_summary"`                    // [Required] <p>Requested, approved and inbound quantity totals.</p>
	InboundOrderList            []InboundOrder                `json:"inbound_order_list"`             // [Required] <p>Inbound orders associated with this IR.</p>
	SkuList                     []ResponseDataSku             `json:"sku_list"`                       // [Required] <p>SKU-level business data.</p>
	WarehouseQty                *WarehouseQty                 `json:"warehouse_qty"`                  // [Required] <p>Optional real-time warehouse receipt/putaway quantities; may be omitted.</p>
	InboundRequestStatusHistory []InboundRequestStatusHistory `json:"inbound_request_status_history"` // [Required] <p>Optional IR status history, in chronological order; returned only when selected.</p>
	ShopeeRemarkList            []ShopeeRemark                `json:"shopee_remark_list"`             // [Required] <p>Optional latest Shopee remark per recorded status; not a full edit history.</p>
	PickupAddressSnapshot       *AvailablePickupAddress       `json:"pickup_address_snapshot"`        // [Required] <p>Saved request-time pickup address, not the current shop address. Omitted unless selected and available.</p>
	OperationInfo               *OperationInfo                `json:"operation_info"`                 // [Required] <p>Optional operation capabilities, returned only when operation_info is explicitly selected in response_optional_fields. Currently includes can_cancel only. Omitted by default; no capability checks run when omitted.</p>
}
type GetInboundRequestListRequest struct {
	InboundId                *string `json:"inbound_id,omitempty" url:"inbound_id,omitempty"`                                   // [Optional] <p>Exact inbound order ID; up to 64 bytes.</p>
	InboundRequestId         *string `json:"inbound_request_id,omitempty" url:"inbound_request_id,omitempty"`                   // [Optional] <p>Exact inbound request ID; up to 64 bytes.</p>
	InboundRequestStatusList *string `json:"inbound_request_status_list,omitempty" url:"inbound_request_status_list,omitempty"` // [Optional] <p>Comma-separated IR statuses (max 20): PENDING_APPROVAL, PENDING_SELLER_APPROVAL, PENDING_SHIPMENT_INFO, APPROVED, READY_TO_INBOUND, INBOUND_IN_PROGRESS, PARTIAL_INBOUND, CLOSED, COMPLETED, REJECTED, CANCELLED, EXPIRED. DRAFT and CANCELLING are unsupported.</p>
	PageNo                   *int64  `json:"page_no,omitempty" url:"page_no,omitempty"`                                         // [Optional] <p>Page number. Default: 1.</p>
	PageSize                 *int64  `json:"page_size,omitempty" url:"page_size,omitempty"`                                     // [Optional] <p>Rows per page. Default 20; max 100, or 20 with warehouse_qty_list.</p>
	RequestInboundTimeFrom   *int64  `json:"request_inbound_time_from,omitempty" url:"request_inbound_time_from,omitempty"`     // [Optional] <p>Optional Unix-second range: provide both from/to, from &lt;= to, span &lt;=90 days, including exact-ID queries. Omit both for no time filter (no default 90-day range). CB requests may have no requested inbound time.</p>
	RequestInboundTimeTo     *int64  `json:"request_inbound_time_to,omitempty" url:"request_inbound_time_to,omitempty"`         // [Optional] <p>Optional Unix-second range: provide both from/to, from &lt;= to, span &lt;=90 days, including exact-ID queries. Omit both for no time filter (no default 90-day range). CB requests may have no requested inbound time.</p>
	ResponseOptionalFields   *string `json:"response_optional_fields,omitempty" url:"response_optional_fields,omitempty"`       // [Optional] <p>Comma-separated optional sections: warehouse_qty_list. Omitted/empty skips optional data and WMS. Max page_size: 20 with quantities; otherwise 100.</p>
	ShippingMethod           *string `json:"shipping_method,omitempty" url:"shipping_method,omitempty"`                         // [Optional] <p>DROPOFF, PICKUP or DELAY_ARRANGE_SHIPMENT.</p>
	WarehouseId              *string `json:"warehouse_id,omitempty" url:"warehouse_id,omitempty"`                               // [Optional] <p>Filter by an available warehouse.</p>
	WarehouseRegion          string  `json:"warehouse_region" url:"warehouse_region"`                                           // [Required] <p>FBS enrollment region of the shop.</p>
	WarehouseSkuIdList       *string `json:"warehouse_sku_id_list,omitempty" url:"warehouse_sku_id_list,omitempty"`             // [Optional] <p>Comma-separated MTSKU IDs (max 50). Match any listed SKU AND all other filters; results and total_count count distinct IRs.</p>
}
type GetInboundRequestListResponse struct {
	BaseResponse                                   // Common response fields
	Response     GetInboundRequestListResponseData `json:"response"` // Response data
}
type GetInboundRequestListResponseData struct {
	TotalCount         int64                        `json:"total_count"`          // [Required] <p>Total number of matching records.</p>
	PageNo             int64                        `json:"page_no"`              // [Required] <p>Current page number, starting at 1.</p>
	InboundRequestList []ResponseDataInboundRequest `json:"inbound_request_list"` // [Required] <p>IRs matching all filters and accessible to the authorized shop.</p>
	WarehouseQtyList   []ResponseDataWarehouseQty   `json:"warehouse_qty_list"`   // [Required] <p>Optional real-time warehouse quantities, keyed by inbound_request_id; may be omitted.</p>
}
type GetInboundTimeSlotListRequest struct {
	HasCarton       *bool                              `json:"has_carton,omitempty"`  // [Optional] <p>Whether planned local_shipping.carton_list is non-empty. Default false. True means cartons at creation; false means none and may require extra lead time. Re-query if changed. Does not override carton_required; creation uses actual carton_list.</p>
	PickupInfo      *RequestPickupInfo                 `json:"pickup_info,omitempty"` // [Optional] <p>PICKUP only; omit for the shop's default pickup address.</p>
	ShippingMethod  string                             `json:"shipping_method"`       // [Required] <p>DROPOFF or PICKUP, as available in get_inbound_creation_rules.</p>
	SkuList         []GetInboundTimeSlotListRequestSku `json:"sku_list"`              // [Required] <p>Requested SKUs/quantities used to calculate capacity.</p>
	WarehouseId     string                             `json:"warehouse_id"`          // [Required] <p>Available inbound warehouse ID.</p>
	WarehouseRegion string                             `json:"warehouse_region"`      // [Required] <p>FBS enrollment region of the shop.</p>
}
type GetInboundTimeSlotListRequestSku struct {
	WarehouseSkuId string `json:"warehouse_sku_id"`   // [Required] <p>Warehouse SKU ID (MTSKU ID / mtsku_id); unique within sku_list.</p>
	RequestQty     int64  `json:"request_qty"`        // [Required] <p>Requested quantity, greater than 0.</p>
	VasList        []Vas  `json:"vas_list,omitempty"` // [Optional] <p>SKU VAS entries (vas_type, bundle_component_qty, vas_remark). Follow current supported_vas_list rules.</p>
}
type GetInboundTimeSlotListResponse struct {
	BaseResponse                                    // Common response fields
	Response     GetInboundTimeSlotListResponseData `json:"response"` // Response data
}
type GetInboundTimeSlotListResponseData struct {
	WarehouseId     string           `json:"warehouse_id"`     // [Required] <p>Warehouse identifier.</p>
	ShippingMethod  string           `json:"shipping_method"`  // [Required] <p>Schedule shipping method: DROPOFF or PICKUP.</p>
	TimeZone        string           `json:"time_zone"`        // [Required] <p>Warehouse IANA time zone; may be empty when no capacity is available.</p>
	DropoffSchedule *DropoffSchedule `json:"dropoff_schedule"` // [Required] <p>DROPOFF only; available_date_list is empty if no dates are available.</p>
	PickupSchedule  *PickupSchedule  `json:"pickup_schedule"`  // [Required] <p>PICKUP only; available_date_list is empty if no dates are available.</p>
}
type GetInboundWarehouseListRequest struct {
	WarehouseRegion string `json:"warehouse_region" url:"warehouse_region"` // [Required] <p>FBS enrollment region of the shop.</p>
}
type GetInboundWarehouseListResponse struct {
	BaseResponse                                     // Common response fields
	Response     GetInboundWarehouseListResponseData `json:"response"` // Response data
}
type GetInboundWarehouseListResponseData struct {
	WarehouseList []Warehouse `json:"warehouse_list"` // [Required] <p>Inbound warehouses available to this authorized shop.</p>
}
type InboundOrder struct {
	InboundId            string `json:"inbound_id"`             // [Required] <p>Inbound order identifier.</p>
	WarehouseId          string `json:"warehouse_id"`           // [Required] <p>Warehouse identifier.</p>
	InboundOrderStatus   string `json:"inbound_order_status"`   // [Required] <p>ASN status: PENDING, PACKED, SHIPPED, SCHEDULED, ARRIVED, WAREHOUSE_PROCESSING, PENDING_PUTAWAY, PUTTING, INBOUND_PROCESSING, INBOUND_DONE, WAREHOUSE_REJECTED, CANCELLED, or UNKNOWN.</p>
	ExpectedDeliveryTime int64  `json:"expected_delivery_time"` // [Required] <p>Expected inbound delivery time, in Unix seconds; 0 if unset.</p>
}
type InboundRequestInboundOrder struct {
	InboundId   string `json:"inbound_id"`   // [Required] <p>Inbound order identifier.</p>
	WarehouseId string `json:"warehouse_id"` // [Required] <p>Warehouse identifier.</p>
}
type InboundRequestStatusHistory struct {
	InboundRequestStatus string `json:"inbound_request_status"` // [Required] <p>IR status: PENDING_APPROVAL, PENDING_SELLER_APPROVAL, PENDING_SHIPMENT_INFO, APPROVED, READY_TO_INBOUND, INBOUND_IN_PROGRESS, PARTIAL_INBOUND, CLOSED, COMPLETED, REJECTED, CANCELLED, EXPIRED. Unmapped values return UNKNOWN.</p>
	UpdatedTime          int64  `json:"updated_time"`           // [Required] <p>Time of this IR status transition, in Unix seconds.</p>
}
type ListShopSku struct {
	ShopItemId    int64  `json:"shop_item_id"`    // [Required] <p>ID of item</p>
	ShopModelId   int64  `json:"shop_model_id"`   // [Required] <p>ID of model</p>
	ShopItemName  string `json:"shop_item_name"`  // [Required] <p>Name of item</p>
	ShopModelName string `json:"shop_model_name"` // [Required] <p>Name of model</p>
	FailReason    string `json:"fail_reason"`     // [Required] <p>Invoice issuance failed reason.</p>
	ShopSkuId     string `json:"shop_sku_id"`     // [Required]
}
type LocalRules struct {
	DropoffRules *DropoffRules `json:"dropoff_rules"` // [Required] <p>Local drop-off rules; omitted if unavailable.</p>
	PickupRules  *PickupRules  `json:"pickup_rules"`  // [Required] <p>Local pickup rules; omitted if unavailable.</p>
}
type LocalShipping struct {
	ShippingMethod *string      `json:"shipping_method,omitempty"` // [Optional] <p>Local method: DROPOFF or PICKUP. Supply only its matching dropoff_info or pickup_info.</p>
	DropoffInfo    *DropoffInfo `json:"dropoff_info,omitempty"`    // [Optional] <p>Required for Local DROPOFF; omit for PICKUP.</p>
	PickupInfo     *PickupInfo  `json:"pickup_info,omitempty"`     // [Optional] <p>Required for Local PICKUP; omit for DROPOFF.</p>
	CartonList     []Carton     `json:"carton_list,omitempty"`     // [Optional] <p>Required only if current carton_required=true; otherwise omit or use []. Any supplied carton must meet all effective carton_constraints, SKU/qty and goods-value checks. With Split Shipment enabled, eligible Local SEA Pickup and whitelisted Dropoff may defer cartons to SC. Match slot-query has_carton to actual carton presence; re-query if changed. Creation rechecks current rules. Later carton completion has no OP API.</p>
}
type OperationInfo struct {
	CanCancel bool `json:"can_cancel"` // [Required] <p>Whether this IR can currently be cancelled through OpenAPI. Combines the OpenAPI cancellation switch with Seller Center rules for IR/ASN states, is_cancelling, IBT restrictions, pickup cutoff and applicable logistics status. Always included, even when false, inside a selected operation_info object. Cancellation revalidates current conditions. Dependency failures return an API error, not a false value.</p>
}
type PickupInfo struct {
	RequestPickupTime *int64  `json:"request_pickup_time,omitempty"` // [Optional] <p>PICKUP required: request_pickup_time from get_inbound_time_slot_list.</p>
	PickupAddressId   *string `json:"pickup_address_id,omitempty"`   // [Optional] <p>PICKUP only. Choose from local_rules.pickup_rules.available_pickup_address_list; omit for the default. Custom address objects are unsupported.</p>
}
type PickupRules struct {
	CartonRequired             bool                     `json:"carton_required"`               // [Required] <p>Whether current PICKUP rules require non-empty carton_list at creation. False permits no cartons when deferral is enabled; returned carton_constraints still apply to supplied cartons. Pickup eligibility/address rules still apply.</p>
	CartonConstraints          *CartonConstraints       `json:"carton_constraints"`            // [Required] <p>Effective constraints for this shipping method, returned even if carton_required=false. Every supplied carton must comply; a null upper limit is disabled.</p>
	AvailablePickupAddressList []AvailablePickupAddress `json:"available_pickup_address_list"` // [Required] <p>Current selectable pickup addresses.</p>
}
type PickupSchedule struct {
	AvailableDateList     []PickupScheduleAvailableDate `json:"available_date_list"`      // [Required] <p>Available warehouse-local pickup dates, not warehouse-arrival dates.</p>
	Recommended           *PickupScheduleAvailableDate  `json:"recommended"`              // [Required] <p>Optional recommendation from current selectable options; copy its timestamp to the corresponding creation field. Omitted if unavailable.</p>
	PickupToWarehouseDays float64                       `json:"pickup_to_warehouse_days"` // [Required] <p>Estimated pickup-to-warehouse transit days; may be fractional or omitted.</p>
}
type PickupScheduleAvailableDate struct {
	Date              string `json:"date"`                // [Required] <p>Warehouse-local date (YYYY-MM-DD), using the returned time zone.</p>
	RequestPickupTime int64  `json:"request_pickup_time"` // [Required] <p>Selectable/recommended pickup date at warehouse-local midnight, in Unix seconds. Copy to local_shipping.pickup_info.request_pickup_time. A date selection, not a midnight pickup promise.</p>
}
type QtySummary struct {
	RequestTotalQty  int64 `json:"request_total_qty"`  // [Required] <p>Total requested quantity for this IR.</p>
	ApprovedTotalQty int64 `json:"approved_total_qty"` // [Required] <p>Total quantity approved by Shopee.</p>
	InboundTotalQty  int64 `json:"inbound_total_qty"`  // [Required] <p>Inbound quantity total across applicable inbound orders.</p>
}
type QueryBrShopBlockStatusResponse struct {
	BaseResponse                                    // Common response fields
	Response     QueryBrShopBlockStatusResponseData `json:"response"` // Response data
}
type QueryBrShopBlockStatusResponseData struct {
	ShopId  int64 `json:"shop_id"`  // [Required] <p>Shopee's unique identifier for a shop.</p>
	IsBlock bool  `json:"is_block"` // [Required] <p>shop blocked status</p>
}
type QueryBrShopEnrollmentStatusResponse struct {
	BaseResponse                                         // Common response fields
	Response     QueryBrShopEnrollmentStatusResponseData `json:"response"` // Response data
}
type QueryBrShopEnrollmentStatusResponseData struct {
	ShopId               int64 `json:"shop_id"`                // [Required] <p>Shopee's unique identifier for a shop</p>
	EnrollmentStatus     int64 `json:"enrollment_status"`      // [Required] <p>1: enable enrollment</p><p>2: disable enrollment</p><p>3: already enrollment</p>
	EnableEnrollmentTime int64 `json:"enable_enrollment_time"` // [Required] <p>The time of this shop able to enroll FBS.</p>
}
type QueryBrShopInvoiceErrorRequest struct {
	PageNo   *int64 `json:"page_no,omitempty"`   // [Optional]
	PageSize *int64 `json:"page_size,omitempty"` // [Optional] <p>max: 100</p>
}
type QueryBrShopInvoiceErrorResponse struct {
	BaseResponse                                     // Common response fields
	Response     QueryBrShopInvoiceErrorResponseData `json:"response"` // Response data
}
type QueryBrShopInvoiceErrorResponseData struct {
	Total int64                                     `json:"total"` // [Required]
	List  []QueryBrShopInvoiceErrorResponseDataList `json:"list"`  // [Required]
}
type QueryBrShopInvoiceErrorResponseDataList struct {
	ShopId              int64         `json:"shop_id"`               // [Required] <p>Shopee's unique identifier for a shop.</p>
	BizRequestType      int64         `json:"biz_request_type"`      // [Required] <p>1: Inbound</p><p>2: Return From Warehouse</p><p>3:&nbsp;Sales order invoice</p><p>4: Move Transfer</p><p>5：IA</p>
	BizRequestId        string        `json:"biz_request_id"`        // [Required] <p>Return by default. The business FBS request order ID.</p>
	FailReason          string        `json:"fail_reason"`           // [Required] <p>Invoice issuance failed reason.</p>
	FailType            int64         `json:"fail_type"`             // [Required] <p>1: sku tax info error</p><p>2: seller tax info error</p>
	InvoiceDeadlineTime int64         `json:"invoice_deadline_time"` // [Required] <p>The expired time of this failed invoice. If expired, then this request order would be cancelled.</p>
	ShopSkuList         []ListShopSku `json:"shop_sku_list"`         // [Required]
	InvoiceId           string        `json:"invoice_id"`            // [Required] <p>Invoice ID</p>
	ReminderDesc        string        `json:"reminder_desc"`         // [Required] <p>remind seller if this block issue is not solved , it will block the shop or item</p>
}
type QueryBrSkuBlockStatusRequest struct {
	ShopSkuId string `json:"shop_sku_id"` // [Required]
}
type QueryBrSkuBlockStatusResponse struct {
	BaseResponse                                   // Common response fields
	Response     QueryBrSkuBlockStatusResponseData `json:"response"` // Response data
}
type QueryBrSkuBlockStatusResponseData struct {
	ShopSkuId     string      `json:"shop_sku_id"`     // [Required] <p>itemID_modelID</p>
	IsBlock       bool        `json:"is_block"`        // [Required] <p>product is blocked and warehouse stock cannot be sold</p>
	ShopItemId    int64       `json:"shop_item_id"`    // [Required] <p>ID of item</p>
	ShopModelId   int64       `json:"shop_model_id"`   // [Required] <p>ID of model</p>
	ShopItemName  string      `json:"shop_item_name"`  // [Required] <p>Name of Item</p>
	ShopModelName string      `json:"shop_model_name"` // [Required] <p>Name of model</p>
	ShopId        interface{} `json:"shop_id"`         // [Required]
}
type Recommended struct {
	Date               string `json:"date"`                 // [Required] <p>Warehouse-local date (YYYY-MM-DD), using the returned time zone.</p>
	RequestInboundTime int64  `json:"request_inbound_time"` // [Required] <p>Selectable/recommended inbound start, in Unix seconds. Copy to local_shipping.dropoff_info.request_inbound_time; no end time required.</p>
	RemainingQuota     int64  `json:"remaining_quota"`      // [Required] <p>Remaining business quota, returned only when the SC display switch is on. Uses slot balance, or daily balance for daily options. Not inventory or additional SKU units; lookup reserves nothing.</p>
}
type RequestLimit struct {
	MaxSkuCount int64 `json:"max_sku_count"` // [Required] <p>Maximum distinct SKU count.</p>
	MinSkuCount int64 `json:"min_sku_count"` // [Required] <p>Minimum distinct SKU count.</p>
	MinTotalQty int64 `json:"min_total_qty"` // [Required] <p>Minimum total requested quantity.</p>
	MaxTotalQty int64 `json:"max_total_qty"` // [Required] <p>Maximum total requested quantity; null means unlimited.</p>
}
type RequestPickupInfo struct {
	PickupAddressId *string `json:"pickup_address_id,omitempty"` // [Optional] <p>PICKUP only. Select an ID from local_rules.pickup_rules.available_pickup_address_list; omit for the default address.</p>
}
type RequestSku struct {
	WarehouseSkuId        string   `json:"warehouse_sku_id"`                   // [Required] <p>Warehouse SKU ID (MTSKU ID / mtsku_id); unique within sku_list.</p>
	RequestQty            int64    `json:"request_qty"`                        // [Required] <p>Requested quantity, greater than 0.</p>
	VasList               []Vas    `json:"vas_list,omitempty"`                 // [Optional] <p>SKU VAS entries (vas_type, bundle_component_qty, vas_remark). Follow current supported_vas_list rules.</p>
	ProductDeclaredPrice  *float64 `json:"product_declared_price,omitempty"`   // [Optional] <p>CB SLS_OFFICIAL only; required if product_declared_price_required=true. Inapplicable to Local.</p>
	CnExportDeclaredPrice *float64 `json:"cn_export_declared_price,omitempty"` // [Optional] <p>CB SLS_OFFICIAL only; required if cn_export_declared_price_required=true. Inapplicable to Local.</p>
}
type ResponseDataInboundRequest struct {
	InboundRequestId           string                       `json:"inbound_request_id"`            // [Required] <p>Inbound request identifier.</p>
	InboundRequestStatus       string                       `json:"inbound_request_status"`        // [Required] <p>IR status: PENDING_APPROVAL, PENDING_SELLER_APPROVAL, PENDING_SHIPMENT_INFO, APPROVED, READY_TO_INBOUND, INBOUND_IN_PROGRESS, PARTIAL_INBOUND, CLOSED, COMPLETED, REJECTED, CANCELLED, EXPIRED. Unmapped values return UNKNOWN.</p>
	IsCancelling               bool                         `json:"is_cancelling"`                 // [Required] <p>True while asynchronous cancellation runs; IR status may remain unchanged.</p>
	WarehouseId                string                       `json:"warehouse_id"`                  // [Required] <p>Warehouse identifier.</p>
	ShippingMethod             string                       `json:"shipping_method"`               // [Required] <p>Shipping method: DROPOFF, PICKUP or DELAY_ARRANGE_SHIPMENT.</p>
	CreationSource             string                       `json:"creation_source"`               // [Required] <p>Creation source: SELLER, SHOPEE or WMS.</p>
	RequestTotalQty            int64                        `json:"request_total_qty"`             // [Required] <p>Total requested quantity for this IR.</p>
	ApprovedTotalQty           int64                        `json:"approved_total_qty"`            // [Required] <p>Total quantity approved by Shopee.</p>
	InboundTotalQty            int64                        `json:"inbound_total_qty"`             // [Required] <p>Inbound quantity total across applicable inbound orders.</p>
	RequestInboundTime         int64                        `json:"request_inbound_time"`          // [Required] <p>Requested inbound slot start, in Unix seconds.</p>
	ApprovedInboundTime        int64                        `json:"approved_inbound_time"`         // [Required] <p>Approved inbound time, in Unix seconds; 0 if unset.</p>
	RequestPickupTime          int64                        `json:"request_pickup_time"`           // [Required] <p>Requested pickup time, in Unix seconds; 0 if inapplicable.</p>
	ApprovedPickupTime         int64                        `json:"approved_pickup_time"`          // [Required] <p>Approved pickup time, in Unix seconds; 0 if unset.</p>
	CreatedTime                int64                        `json:"created_time"`                  // [Required] <p>Creation time, in Unix seconds.</p>
	UpdatedTime                int64                        `json:"updated_time"`                  // [Required] <p>Last update time, in Unix seconds.</p>
	InboundOrderList           []InboundRequestInboundOrder `json:"inbound_order_list"`            // [Required] <p>Inbound orders associated with this IR.</p>
	IsCrossDock                bool                         `json:"is_cross_dock"`                 // [Required] <p>Whether an associated inbound order uses cross-dock fulfillment.</p>
	DestinationWarehouseIdList []string                     `json:"destination_warehouse_id_list"` // [Required] <p>Destination warehouse IDs for cross-dock fulfillment.</p>
}
type ResponseDataSku struct {
	WarehouseSkuId string    `json:"warehouse_sku_id"` // [Required] <p>Warehouse SKU ID (MTSKU ID / mtsku_id).</p>
	ShopSkuList    []ShopSku `json:"shop_sku_list"`    // [Required] <p>Shop SKU mappings visible to the authorized shop.</p>
	RequestQty     int64     `json:"request_qty"`      // [Required] <p>Requested quantity for this SKU.</p>
	ApprovedQty    int64     `json:"approved_qty"`     // [Required] <p>Approved quantity for this SKU.</p>
	ShippedQty     int64     `json:"shipped_qty"`      // [Required] <p>Shipped quantity excluding cancelled inbound orders; null if no order is available to aggregate.</p>
	InboundQty     int64     `json:"inbound_qty"`      // [Required] <p>Inbound quantity for this SKU.</p>
	ShopeeRemark   string    `json:"shopee_remark"`    // [Required] <p>Shopee approval/adjustment remark for this SKU row.</p>
	IsRemoved      bool      `json:"is_removed"`       // [Required] <p>Whether this SKU row was removed from this IR; unrelated to product deletion/delisting.</p>
}
type ResponseDataWarehouseQty struct {
	InboundRequestId string `json:"inbound_request_id"` // [Required] <p>Inbound request identifier.</p>
	ReceivedTotalQty int64  `json:"received_total_qty"` // [Required] <p>Total quantity received by the warehouse.</p>
	PutawayTotalQty  int64  `json:"putaway_total_qty"`  // [Required] <p>Total quantity put away by the warehouse.</p>
}
type ShopeeRemark struct {
	InboundRequestStatus string `json:"inbound_request_status"` // [Required] <p>IR status: PENDING_APPROVAL, PENDING_SELLER_APPROVAL, PENDING_SHIPMENT_INFO, APPROVED, READY_TO_INBOUND, INBOUND_IN_PROGRESS, PARTIAL_INBOUND, CLOSED, COMPLETED, REJECTED, CANCELLED, EXPIRED. Unmapped values return UNKNOWN.</p>
	ShopeeRemark         string `json:"shopee_remark"`          // [Required] <p>Latest remark for this status; not a full edit history.</p>
	UpdatedTime          int64  `json:"updated_time"`           // [Required] <p>Last edit time of this Shopee remark, in Unix seconds.</p>
}
type ShopSku struct {
	ShopSkuId   string `json:"shop_sku_id"`   // [Required] <p>Shop SKU ID (MPSKU ID / mpsku_id): {shop_item_id}_{shop_model_id}.</p>
	ShopItemId  int64  `json:"shop_item_id"`  // [Required] <p>Marketplace item ID (MP Item ID).</p>
	ShopModelId int64  `json:"shop_model_id"` // [Required] <p>Marketplace model ID (MP Model ID).</p>
}
type Sku struct {
	WarehouseSkuId string `json:"warehouse_sku_id"` // [Required] <p>MTSKU ID (mtsku_id) already declared in this IR.</p>
	Qty            int64  `json:"qty"`              // [Required] <p>Quantity in this carton; must be greater than 0.</p>
}
type SkuBreakdown struct {
	WarehouseSkuId string `json:"warehouse_sku_id"` // [Required] <p>Warehouse SKU ID (MTSKU ID / mtsku_id).</p>
	ReceivedQty    int64  `json:"received_qty"`     // [Required] <p>Quantity of this SKU received by the warehouse.</p>
	PutawayQty     int64  `json:"putaway_qty"`      // [Required] <p>Quantity of this SKU put away by the warehouse.</p>
	ShortageQty    int64  `json:"shortage_qty"`     // [Required] <p>Warehouse shortage quantity for this SKU.</p>
	DamagedQty     int64  `json:"damaged_qty"`      // [Required] <p>Warehouse damaged quantity for this SKU.</p>
	SurplusQty     int64  `json:"surplus_qty"`      // [Required] <p>Warehouse surplus quantity for this SKU.</p>
	WrongSkuQty    int64  `json:"wrong_sku_qty"`    // [Required] <p>Warehouse wrong-SKU quantity for this SKU.</p>
}
type SupportedVas struct {
	VasType        string   `json:"vas_type"`        // [Required] <p>VAS type: LABELING, BUNDLING, REPACKAGING, OPEN_CARTON, TEAR_BUNDLE, TRUCK_UNLOADING, INBOUND_AS_NEW_SKU. Use only types currently supported for this seller.</p>
	RequiredFields []string `json:"required_fields"` // [Required] <p>Required VAS fields. BUNDLING requires bundle_component_qty and vas_remark.</p>
}
type Vas struct {
	VasType            string  `json:"vas_type"`                       // [Required] <p>VAS type: LABELING, BUNDLING, REPACKAGING, OPEN_CARTON, TEAR_BUNDLE, TRUCK_UNLOADING, INBOUND_AS_NEW_SKU. Must be in supported_vas_list; no duplicate type per SKU.</p>
	BundleComponentQty *int64  `json:"bundle_component_qty,omitempty"` // [Optional] <p>Required for BUNDLING; must be greater than 0.</p>
	VasRemark          *string `json:"vas_remark,omitempty"`           // [Optional] <p>VAS instructions for this SKU, not an IR seller remark. Required for BUNDLING; max 300 bytes.</p>
}
type Warehouse struct {
	WarehouseId      string `json:"warehouse_id"`      // [Required] <p>Warehouse identifier.</p>
	WarehouseName    string `json:"warehouse_name"`    // [Required] <p>Warehouse display name.</p>
	WarehouseAddress string `json:"warehouse_address"` // [Required] <p>Warehouse address; empty if unconfigured.</p>
}
type WarehouseQty struct {
	ReceivedTotalQty int64          `json:"received_total_qty"` // [Required] <p>Total quantity received by the warehouse.</p>
	PutawayTotalQty  int64          `json:"putaway_total_qty"`  // [Required] <p>Total quantity put away by the warehouse.</p>
	SkuBreakdown     []SkuBreakdown `json:"sku_breakdown"`      // [Required] <p>Warehouse quantities by SKU.</p>
}
