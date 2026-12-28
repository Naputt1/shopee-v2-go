package goshopee

type AddItemRequest struct {
	AttributeList        []Attribute        `json:"attribute_list,omitempty"`         // [Optional] This field is optional(expect Indonesia) depending on the specific attribute under different categories. Should call shopee.item.GetAttributes to get attribute first. Must contain all all mandatory attribute.
	AuthorisedBrandId    *int64             `json:"authorised_brand_id,omitempty"`    // [Optional] <p>ID of authorised reseller brand.</p>
	BcrsSetting          *BcrsSetting       `json:"bcrs_setting,omitempty"`           // [Optional] <p>BCRS container settings for the item's default model. To specify settings for variations created later, use model[].bcrs_setting in v2.product.init_tier_variation or model_list[].bcrs_setting in v2.product.add_model. An omitted setting, an empty object, or an empty container_unit_list is treated as not provided; it cannot clear existing BCRS settings. If is_bcrs is explicitly false, this setting is ignored. Do not submit total_refundable_container_quantity, which is not a request field.</p>
	Brand                *Brand             `json:"brand,omitempty"`                  // [Optional]
	CategoryId           int64              `json:"category_id"`                      // [Required] ID of category
	CertificationInfo    *CertificationInfo `json:"certification_info,omitempty"`     // [Optional] <p>For PH product certification input<br />Required for some category and attribute option</p>
	CompatibilityInfo    *CompatibilityInfo `json:"compatibility_info,omitempty"`     // [Optional]
	ComplaintPolicy      *ComplaintPolicy   `json:"complaint_policy,omitempty"`       // [Optional] Complaint Policy for item. Only required for local PL sellers, ignored otherwise.
	Condition            *string            `json:"condition,omitempty"`              // [Optional] <p>Condition of item, USED、Used and used will be mapped to Used; NEW、New and new will be mapped to New. Required for BR.</p>
	CsspId               *int64             `json:"cssp_id,omitempty"`                // [Optional] <p>The ID of the country-specific Standardized Shop Product (CSSP) to associate with the default model of the new item. The value must be greater than 0 when provided. This field is required when ssp_id is provided.</p>
	Description          *string            `json:"description,omitempty"`            // [Optional] if description_type is normal , Description information should be set by this field.
	DescriptionInfo      *DescriptionInfo   `json:"description_info,omitempty"`       // [Optional] New description field. Only whitelist sellers can use it. If you use the field, please upload the description_type=extended otherwise api will return error. If you don't use this field, you don't need to upload the description_type or upload description_type=normal
	DescriptionType      *DescriptionType   `json:"description_type,omitempty"`       // [Optional] Values: See Data Definition- description_type (normal , extended). If you want to use extended_description, this field must be inputed
	Dimension            *Dimension         `json:"dimension,omitempty"`              // [Optional] <p>The dimension of this item.</p>
	DsCatRcmdId          *string            `json:"ds_cat_rcmd_id,omitempty"`         // [Optional] <p>category recommendation service id</p>
	GtinCode             *string            `json:"gtin_code,omitempty"`              // [Optional] <p>- GTIN is an identifier for trade items, developed by the international organization GS1.<br />- They have 8 to 14 digits. The most common are UPC, EAN, JAN and ISBN.<br />- GTIN will help boost positioning in online marketing channels like Google and Facebook.<br />- That incorporation with GTIN will also aid in Search and Recommendation in Shopee itself allowing buyers to have higher likelihood of finding one's listing.<br /></p><p><br /></p><p>Note: If you want to set “Item without GTIN”, please pass the gtin_code as "00".<br /><br />The validation rule is based on the value return in gtin_validation_rule" field in v2.product.get_item_limit API</p><p><b>- Mandatory</b>:&nbsp;This field is required and must contain a correctly formatted GTiN number.</p><p><b>- Flexible</b>: This field is required and must contain either a correctly formatted GTlN number or "00" to declare that the item/model has no valid GTlN.<br /><b>- Optional:</b> This field is optional and can contain a correctly formatted GTiN number, "00" or be omitted entirely.</p>
	Image                *RequestImage      `json:"image"`                            // [Required] Item images
	IsBcrs               *bool              `json:"is_bcrs,omitempty"`                // [Optional] <p>Whether the item is subject to the Beverage Container Return Scheme (BCRS). true: BCRS item; false: non-BCRS item. Applicable only to eligible shops and items in Singapore. Omit this field when BCRS is not applicable. Omitting this field does not set a default BCRS value; the applicable BCRS mandatory rule may require it when creating an eligible item. Setting false is subject to the shop's BCRS opt-out policy. If false is supplied, bcrs_setting in the same item request is ignored.</p>
	ItemDangerous        *int64             `json:"item_dangerous,omitempty"`         // [Optional] This field is only applicable for local sellers in Indonesia and Malaysia. Use this field to identify whether a product is a dangerous product. 0 for non-dangerous product and 1 for dangerous product. For more information, please visit the market's respective Seller Education Hub.
	ItemName             string             `json:"item_name"`                        // [Required] Item name
	ItemSku              *string            `json:"item_sku,omitempty"`               // [Optional] SKU tag of item
	ItemStatus           *ItemStatus        `json:"item_status,omitempty"`            // [Optional] Item status, could be UNLIST or NORMAL
	LogisticInfo         []Logistic         `json:"logistic_info"`                    // [Required] Logistic channel setting
	MedicineId           *int64             `json:"medicine_id,omitempty"`            // [Optional] <p>[For ID、TH、MY local sellers] as a unique identifier for each standardized medicine, the medicine id can only be obtained offline</p>
	OriginalPrice        float64            `json:"original_price"`                   // [Required] Item price
	PreOrder             *ItemPreOrder      `json:"pre_order,omitempty"`              // [Optional] Pre order setting
	PromotionImages      *Image             `json:"promotion_images,omitempty"`       // [Optional] <p>Promotion Image<br />Currently only allow one promoton image<br />You could set promotion image only if the product images' ratio is 3:4<br /></p>
	PurchaseLimitInfo    *PurchaseLimitInfo `json:"purchase_limit_info,omitempty"`    // [Optional] <p>purchase limit info</p>
	ScheduledPublishTime *int64             `json:"scheduled_publish_time,omitempty"` // [Optional] <p>Scheduled publish time of this item:&nbsp;</p><p>1) Can only set scheduled_publish_time for item with UNLIST status</p><p>2) Can only set the time from current time +1hour to current time +90days, and the time is only allowed to be accurate to the minute</p>
	SellerStock          []SellerStock      `json:"seller_stock,omitempty"`           // [Optional] <p>seller stock（Please notice that stock(including Seller Stock and Shopee Stock) should be larger than or equal to real-time reserved stock）</p>
	SizeChartInfo        *SizeChartInfo     `json:"size_chart_info,omitempty"`        // [Optional]
	SspId                *int64             `json:"ssp_id,omitempty"`                 // [Optional] <p>The ID of the Standardized Shop Product (SSP) to associate with the default model of the new item. The value must be greater than 0 when provided. If ssp_id is provided, cssp_id must also be provided.</p>
	TaxInfo              *TaxInfo           `json:"tax_info,omitempty"`               // [Optional] Tax information
	VideoUploadId        []string           `json:"video_upload_id,omitempty"`        // [Optional] Video upload ID returned from video uploading API. Only accept one video_upload_id.
	Weight               float64            `json:"weight"`                           // [Required] <p>The weight of this item, the unit is KG.</p>
	Wholesale            []Wholesale        `json:"wholesale,omitempty"`              // [Optional] Wholesale setting
}
type AddItemResponse struct {
	BaseResponse                     // Common response fields
	Response     AddItemResponseData `json:"response"`                // Response data
	DebugMessage string              `json:"debug_message,omitempty"` //
}
type AddItemResponseData struct {
	Description     string                     `json:"description"`      // [Required] Description of item
	Weight          float64                    `json:"weight"`           // [Required] <p>The weight of this item, the unit is KG.<br /></p>
	PreOrder        *ItemPreOrder              `json:"pre_order"`        // [Required] Pre order setting
	ItemName        string                     `json:"item_name"`        // [Required] Item name
	Images          *Images                    `json:"images"`           // [Required] Item images
	ItemStatus      ItemStatus                 `json:"item_status"`      // [Required] Item status
	PriceInfo       *ResponseDataPriceInfo     `json:"price_info"`       // [Required] Item price info
	LogisticInfo    []LogisticInfo             `json:"logistic_info"`    // [Required] Logistic setting
	ItemId          int64                      `json:"item_id"`          // [Required] Item ID
	Attribute       []Attribute                `json:"attribute"`        // [Required] Item attributes
	CategoryId      int64                      `json:"category_id"`      // [Required] Category ID
	Dimension       *Dimension                 `json:"dimension"`        // [Required] <p>The dimension of this item.<br /></p>
	Condition       string                     `json:"condition"`        // [Required] Item condition, could be NEW or USED
	VideoInfo       []GlobalItemVideo          `json:"video_info"`       // [Required] Item video
	Wholesale       []Wholesale                `json:"wholesale"`        // [Required] Wholesale setting
	Brand           *Brand                     `json:"brand"`            // [Required]
	ItemDangerous   int64                      `json:"item_dangerous"`   // [Required] This field is only applicable for local sellers in Indonesia and Malaysia. Use this field to identify whether a product is a dangerous product. 0 for non-dangerous product and 1 for dangerous product. For more information, please visit the market's respective Seller Education Hub.
	DescriptionInfo *DescriptionInfo           `json:"description_info"` // [Required] New description field. Only whitelist sellers can use it. If item with extended_description this field will return, otherwise do not return.
	DescriptionType DescriptionType            `json:"description_type"` // [Required] Values: See Data Definition- description_type (normal , extended).
	ComplaintPolicy *ComplaintPolicy           `json:"complaint_policy"` // [Required] Complaint Policy for item. Only returned for local PL sellers.
	SellerStock     []SellerStock              `json:"seller_stock"`     // [Required] seller stock
	ItemSku         string                     `json:"item_sku"`         // [Required]
	SizeChartInfo   *ResponseDataSizeChartInfo `json:"size_chart_info"`  // [Required]
	TaxInfo         *ResponseDataTaxInfo       `json:"tax_info"`         // [Required]
}
type AddKitItemRequest struct {
	ItemSetting *ItemSetting `json:"item_setting"`           // [Required]
	SyncSetting *SyncSetting `json:"sync_setting,omitempty"` // [Optional]
}
type AddKitItemResponse struct {
	BaseResponse                        // Common response fields
	Response     AddKitItemResponseData `json:"response"` // Response data
}
type AddKitItemResponseData struct {
	ItemId int64 `json:"item_id"` // [Required]
}
type AddModelRequest struct {
	ItemId    int64                  `json:"item_id"`    // [Required] ID of item
	ModelList []AddModelRequestModel `json:"model_list"` // [Required] Model list
}
type AddModelRequestModel struct {
	TierIndex     []int64       `json:"tier_index"`             // [Required] <p>Tier index of this model.</p><p><br /></p><p>If you want to update one tier/two tier to no tier, can just pass the tier_variation and standardise_tier_variation as [], and pass the model &gt;&gt; tier_index as [], meanwhile pass the original_price, seller_stock, etc., to set the price and stock for the modified product with no tier structure.</p>
	OriginalPrice float64       `json:"original_price"`         // [Required] <p>Original price of this model.</p><p><b><font color="#c24f4a">For CO local VAT responsible seller：</font></b>Please remember the price you set in here must be VAT inclusive. If you have any doubts on how to calculate VAT for your product please refer to the Seller Education Hub（https://seller.shopee.com.co/edu/article/13565）<br /></p>
	ModelSku      *string       `json:"model_sku,omitempty"`    // [Optional] Seller SKU of this model, model_sku length information needs to be no more than 100 characters.
	SellerStock   []SellerStock `json:"seller_stock"`           // [Required] <p>new stock info（Please notice that stock(including Seller Stock and Shopee Stock) should be larger than or equal to real-time reserved stock）<br /></p>
	GtinCode      *string       `json:"gtin_code,omitempty"`    // [Optional] <p>- GTIN is an identifier for trade items, developed by the international organization GS1.</p><p>- They have 8 to 14 digits. The most common are UPC, EAN, JAN and ISBN.<br />- GTIN will help boost positioning in online marketing channels like Google and Facebook.<br />- That incorporation with GTIN will also aid in Search and Recommendation in Shopee itself allowing buyers to have higher likelihood of finding one's listing.<br /></p><p><br /></p><p>Note: If you want to set “Item without GTIN”, please pass the gtin_code as "00".<br /><br />The validation rule is based on the value return in gtin_validation_rule" field in v2.product.get_item_limit API</p><p>- <b>Mandatory</b>:&nbsp;This field is required and must contain a correctly formatted GTiN number.</p><p>- <b>Flexible</b>: This field is required and must contain either a correctly formatted GTlN number or "00" to declare that the item/model has no valid GTlN.<br />- <b>Optional</b>: This field is optional and can contain a correctly formatted GTiN number, "00" or be omitted entirely.</p>
	Weight        *float64      `json:"weight,omitempty"`       // [Optional] <p>The weight of this model, the unit is KG.</p><p>If don't set the weight of this model, will use the weight of item by default.</p><p>If set the dimension of this model, them must set the weight of this model.</p>
	Dimension     *Dimension    `json:"dimension,omitempty"`    // [Optional] <p>The dimension of this model.</p><p>If don't set the dimension of this model, will use the dimension of item by default.</p>
	PreOrder      *ItemPreOrder `json:"pre_order,omitempty"`    // [Optional] <p>Pre-order information of this model.</p><p><br /></p><p>Notes:&nbsp;</p><p>If don't set the DTS of this model, will use the DTS of the item by default.</p>
	SspId         *int64        `json:"ssp_id,omitempty"`       // [Optional] <p>The ID of the Standardized Shop Product (SSP) to associate with the default model of the new item. The value must be greater than 0 when provided. If ssp_id is provided, cssp_id must also be provided.</p>
	CsspId        *int64        `json:"cssp_id,omitempty"`      // [Optional] <p>The ID of the country-specific Standardized Shop Product (CSSP) to associate with the default model of the new item. The value must be greater than 0 when provided. This field is required when ssp_id is provided.</p>
	BcrsSetting   *BcrsSetting  `json:"bcrs_setting,omitempty"` // [Optional] <p>BCRS container settings for this model. The item-level BCRS flag is set through is_bcrs in v2.product.add_item or v2.product.update_item. An omitted setting, an empty object, or an empty container_unit_list is treated as not provided; it cannot clear existing BCRS settings. Do not submit total_refundable_container_quantity, which is not a request field. For a BCRS item, provide valid container settings for each new model as required by the applicable BCRS rules.</p>
}
type AddModelResponse struct {
	BaseResponse                      // Common response fields
	Response     AddModelResponseData `json:"response"`                // Response data
	DebugMessage string               `json:"debug_message,omitempty"` //
}
type AddModelResponseData struct {
	Model []ResponseDataModel `json:"model"` // [Required]
}
type AdvanceStock struct {
	InTransitAdvanceStock interface{} `json:"in_transit_advance_stock"` // [Required]
	SellableAdvanceStock  interface{} `json:"sellable_advance_stock"`   // [Required]
}
type Aitem struct {
	AshopId          int64          `json:"ashop_id"`           // [Required] <p>ID of SIP Affiliate Shop.</p>
	AshopRegion      string         `json:"ashop_region"`       // [Required] <p>Region of SIP Affiliate Shop.</p>
	AitemId          int64          `json:"aitem_id"`           // [Required] <p>ID of item under SIP Affiliate Shop corresponding to the P Item.</p>
	ModelMappingList []ModelMapping `json:"model_mapping_list"` // [Required] <p>If the P Item does not have model, then the model_mapping_list will not be returned.</p>
}
type Attribute struct {
	AttributeId        int64            `json:"attribute_id"`                   // [Required] ID of attribute.
	AttributeValueList []AttributeValue `json:"attribute_value_list,omitempty"` // [Optional]
}
type AttributeAttributeValue struct {
	ValueId int64 `json:"value_id"` // [Required] ID of attribute value.
}
type AttributeEdit struct {
	IsLocked                bool          `json:"is_locked"`                  // [Required] <p>Whether the field is locked and cannot be edited.</p>
	Tip                     string        `json:"tip"`                        // [Required] <p>Transify key of the lock reason. Empty string when not locked.</p>
	Placeholders            *Placeholders `json:"placeholders"`               // [Required] <p>Values for the placeholders in tip. Map key is the placeholder name.</p>
	IsSspLock               bool          `json:"is_ssp_lock"`                // [Required] <p>Whether the lock is caused by SSP.</p>
	BlockingAttributeIdList []uint64      `json:"blocking_attribute_id_list"` // [Required] <p>Attribute IDs that are locked.</p>
	NoBlockAttributeList    []uint64      `json:"no_block_attribute_list"`    // [Required] <p>Attribute IDs that are not affected by the lock.</p>
}
type Attributes struct {
	AttributeId     *uint64           `json:"attribute_id,omitempty"`     // [Optional] <p>Attribute ID.</p>
	AttributeValues []AttributeValues `json:"attribute_values,omitempty"` // [Optional] <p>Attribute values. Use value_id for a predefined value; use raw_value for a custom value; use raw_value with unit for a quantitative value.</p>
}
type AttributeTreeAttributeInfo struct {
	InputType           int64    `json:"input_type"`            // [Required] <p>SINGLE_DROP_DOWN = 1 <br />SINGLE_COMBO_BOX = 2 <br />FREE_TEXT_FILED&nbsp; &nbsp; &nbsp; &nbsp; = 3 <br />MULTI_DROP_DOWN&nbsp; &nbsp;= 4 <br />MULTI_COMBO_BOX&nbsp; &nbsp;= 5&nbsp;<br /></p>
	InputValidationType int64    `json:"input_validation_type"` // [Required] <p>VALIDATOR_NO_VALIDATE_TYPE =&nbsp; 0 <br />VALIDATOR_INT_TYPE = 1&nbsp;</p><p>VALIDATOR_STRING_TYPE = 2</p><p>VALIDATOR_FLOAT_TYPE = 3&nbsp;</p><p>VALIDATOR_DATE_TYPE = 4<br /></p>
	FormatType          int64    `json:"format_type"`           // [Required] <p>FORMAT_NORMAL = 1</p><p>FORMAT_QUANTITATIVE_WITH_UNIT = 2<br /></p>
	DateFormatType      int64    `json:"date_format_type"`      // [Required] <p>YEAR_MONTH_DATE = 0 (DD/MM/YYYY)</p><p>YEAR_MONTH = 1 (MM/YYYY)<br /></p>
	AttributeUnitList   []string `json:"attribute_unit_list"`   // [Required] <p>Attribute's available units list</p>
	MaxValueCount       int64    `json:"max_value_count"`       // [Required] <p>Max selected value count&nbsp;</p>
	Introduction        string   `json:"introduction"`          // [Required] <p>Introduction for special Attribute</p>
	IsOem               bool     `json:"is_oem"`                // [Required]
	SupportSearchValue  bool     `json:"support_search_value"`  // [Required] <p>Indicates whether this attribute has searchable values.</p><p>If yes, please call <b>v2.product.search_attribute_value_list</b> to get the default values</p>
	IsKeyAttribute      bool     `json:"is_key_attribute"`      // [Required]
}
type AttributeTreeAttributeValue struct {
	ValueId            int64         `json:"value_id"`             // [Required] <p>Value ID</p>
	Name               string        `json:"name"`                 // [Required] <p>Value name</p>
	ValueUnit          string        `json:"value_unit"`           // [Required] <p>Value unit</p>
	ChildAttributeList []interface{} `json:"child_attribute_list"` // [Required] <p>Child attributes for the value of parent attribute<br />The structure content is the same as attribute_tree<br /></p>
	MultiLang          []MultiLang   `json:"multi_lang"`           // [Required] <p>Translate results for display</p>
}
type AttributeValue struct {
	ValueId           int64   `json:"value_id"`                      // [Required] ID of attribute value. In the following cases, the value id needs to be uploaded as 0, and original_value_name is mandatory, needs to be filled in customized value. (1) AttributeInputType is TEXT_FILED; (2) AttributeInputType is COMBO_BOX or MULTIPLE_SELECT_COMBO_BOX, and the seller want to fill in a customized value.
	OriginalValueName *string `json:"original_value_name,omitempty"` // [Optional] Value name. original_value_name from produc.get_attributes api. If value id=0, this field is required. If AttributeType is DATE_TYPE or TIMESTAMP_TYPE, you can upload timestamp(string type) as the original_value_name.
	ValueUnit         *string `json:"value_unit,omitempty"`          // [Optional] Unit of attribute value (quantitative attribute only).
}
type AttributeValues struct {
	ValueId  *uint64 `json:"value_id,omitempty"`  // [Optional] <p>Predefined attribute value ID. Takes priority when not 0.</p>
	RawValue *string `json:"raw_value,omitempty"` // [Optional] <p>Custom value.</p>
	Unit     *string `json:"unit,omitempty"`      // [Optional] <p>Unit, used together with raw_value.</p>
}
type AttrValInfo struct {
	AttrValId          *int64  `json:"attr_val_id,omitempty"`           // [Optional] <p>The attribute value ID.</p>
	AttrVal            *string `json:"attr_val,omitempty"`              // [Optional] <p>Attribute metadata that may be omitted by the current search converter.</p>
	AttrValDisplayName *string `json:"attr_val_display_name,omitempty"` // [Optional] <p>Attribute metadata that may be omitted by the current search converter.</p>
	CustomValue        *string `json:"custom_value,omitempty"`          // [Optional] <p>A custom attribute value when applicable.</p>
}
type AutoEnrollItems struct {
	ItemId    *int64     `json:"item_id,omitempty"`    // [Optional] <p>The ID of the item.</p>
	SspId     *int64     `json:"ssp_id,omitempty"`     // [Optional] <p>The ID of the Standardized Shop Product (SSP).</p>
	ModelCssp *ModelCssp `json:"model_cssp,omitempty"` // [Optional] <p>The model and CSSP mapping recommended for the item.</p>
}
type BatchAddItemRequest struct {
	ItemList []BatchAddItemRequestItem `json:"item_list"` // [Required] <p>The item list to batch add. The list size must be between 1 and 100.</p>
}
type BatchAddItemRequestItem struct {
	OriginalPrice        float64                `json:"original_price"`                   // [Required] Item price
	Description          string                 `json:"description"`                      // [Required] if description_type is normal , Description information should be set by this field.
	Weight               float64                `json:"weight"`                           // [Required] <p>The weight of this item, the unit is KG.</p>
	ItemName             string                 `json:"item_name"`                        // [Required] Item name
	ItemStatus           *ItemStatus            `json:"item_status,omitempty"`            // [Optional] Item status, could be UNLIST or NORMAL
	Dimension            *Dimension             `json:"dimension,omitempty"`              // [Optional] <p>The dimension of this item.</p>
	LogisticInfo         []Logistic             `json:"logistic_info"`                    // [Required] Logistic channel setting
	AttributeList        []Attribute            `json:"attribute_list,omitempty"`         // [Optional] This field is optional(expect Indonesia) depending on the specific attribute under different categories. Should call shopee.item.GetAttributes to get attribute first. Must contain all all mandatory attribute.
	CategoryId           int64                  `json:"category_id"`                      // [Required] ID of category
	Image                *RequestImage          `json:"image"`                            // [Required] Item images
	PreOrder             *ItemPreOrder          `json:"pre_order,omitempty"`              // [Optional] Pre order setting
	ItemSku              *string                `json:"item_sku,omitempty"`               // [Optional] SKU tag of item
	Condition            *string                `json:"condition,omitempty"`              // [Optional] Condition of item, could be USED or NEW
	Wholesale            []Wholesale            `json:"wholesale,omitempty"`              // [Optional] Wholesale setting
	VideoUploadId        []string               `json:"video_upload_id,omitempty"`        // [Optional] Video upload ID returned from video uploading API. Only accept one video_upload_id.
	Brand                *Brand                 `json:"brand,omitempty"`                  // [Optional]
	ItemDangerous        *int64                 `json:"item_dangerous,omitempty"`         // [Optional] This field is only applicable for local sellers in Indonesia and Malaysia. Use this field to identify whether a product is a dangerous product. 0 for non-dangerous product and 1 for dangerous product. For more information, please visit the market's respective Seller Education Hub.
	TaxInfo              *TaxInfo               `json:"tax_info,omitempty"`               // [Optional] Tax information
	ComplaintPolicy      *ComplaintPolicy       `json:"complaint_policy,omitempty"`       // [Optional] Complaint Policy for item. Only required for local PL sellers, ignored otherwise.
	DescriptionInfo      *DescriptionInfo       `json:"description_info,omitempty"`       // [Optional] New description field. Only whitelist sellers can use it. If you use the field, please upload the description_type=extended otherwise api will return error. If you don't use this field, you don't need to upload the description_type or upload description_type=normal
	DescriptionType      *DescriptionType       `json:"description_type,omitempty"`       // [Optional] Values: See Data Definition- description_type (normal , extended). If you want to use extended_description, this field must be inputed
	SellerStock          []SellerStock          `json:"seller_stock,omitempty"`           // [Optional] <p>seller stock（Please notice that stock(including Seller Stock and Shopee Stock) should be larger than or equal to real-time reserved stock）</p>
	GtinCode             *string                `json:"gtin_code,omitempty"`              // [Optional] <p>- GTIN is an identifier for trade items, developed by the international organization GS1.<br />- They have 8 to 14 digits. The most common are UPC, EAN, JAN and ISBN.<br />- GTIN will help boost positioning in online marketing channels like Google and Facebook.<br />- That incorporation with GTIN will also aid in Search and Recommendation in Shopee itself allowing buyers to have higher likelihood of finding one's listing.<br /></p><p><br /></p><p>Note: If you want to set “Item without GTIN”, please pass the gtin_code as "00".<br /><br />The validation rule is based on the value return in gtin_validation_rule" field in v2.product.get_item_limit API</p><p><b>- Mandatory</b>:&nbsp;This field is required and must contain a correctly formatted GTiN number.</p><p><b>- Flexible</b>: This field is required and must contain either a correctly formatted GTlN number or "00" to declare that the item/model has no valid GTlN.<br /><b>- Optional:</b> This field is optional and can contain a correctly formatted GTiN number, "00" or be omitted entirely.</p>
	DsCatRcmdId          *string                `json:"ds_cat_rcmd_id,omitempty"`         // [Optional] <p>category recommendation service id</p>
	PromotionImages      *Image                 `json:"promotion_images,omitempty"`       // [Optional] <p>Promotion Image<br />Currently only allow one promoton image<br />You could set promotion image only if the product images' ratio is 3:4<br /></p>
	CompatibilityInfo    *CompatibilityInfo     `json:"compatibility_info,omitempty"`     // [Optional]
	ScheduledPublishTime *int64                 `json:"scheduled_publish_time,omitempty"` // [Optional] <p>Scheduled publish time of this item:&nbsp;</p><p>1) Can only set scheduled_publish_time for item with UNLIST status</p><p>2) Can only set the time from current time +1hour to current time +90days, and the time is only allowed to be accurate to the minute</p>
	AuthorisedBrandId    *int64                 `json:"authorised_brand_id,omitempty"`    // [Optional] <p>ID of authorised reseller brand.</p>
	SizeChartInfo        *SizeChartInfo         `json:"size_chart_info,omitempty"`        // [Optional]
	CertificationInfo    *ItemCertificationInfo `json:"certification_info,omitempty"`     // [Optional] <p>For PH product certification input<br />Required for some category and attribute option</p>
	PurchaseLimitInfo    *PurchaseLimitInfo     `json:"purchase_limit_info,omitempty"`    // [Optional] <p>purchase limit info</p>
	MedicineId           *int64                 `json:"medicine_id,omitempty"`            // [Optional] <p>[Only for ID local sellers] as a unique identifier for each standardized medicine, the medicine id can only be obtained offline</p>
	SspId                *int64                 `json:"ssp_id,omitempty"`                 // [Optional] <p>The ID of the Standardized Shop Product (SSP) to associate with the default model of the new item. The value must be greater than 0 when provided. If ssp_id is provided, cssp_id must also be provided.</p>
	CsspId               *int64                 `json:"cssp_id,omitempty"`                // [Optional] <p>The ID of the country-specific Standardized Shop Product (CSSP) to associate with the default model of the new item. The value must be greater than 0 when provided. This field is required when ssp_id is provided.</p>
	IsBcrs               *bool                  `json:"is_bcrs,omitempty"`                // [Optional] <p>Whether the item is subject to the Beverage Container Return Scheme (BCRS). true: BCRS item; false: non-BCRS item. Applicable only to eligible shops and items in Singapore. Omit this field when BCRS is not applicable. Omitting this field does not set a default BCRS value; the applicable BCRS mandatory rule may require it when creating an eligible item. Setting false is subject to the shop's BCRS opt-out policy. If false is supplied, bcrs_setting in the same item request is ignored.</p>
	BcrsSetting          *BcrsSetting           `json:"bcrs_setting,omitempty"`           // [Optional] <p>BCRS container settings for the item's default model. To specify settings for variations created later, use model[].bcrs_setting in v2.product.init_tier_variation or model_list[].bcrs_setting in v2.product.add_model. An omitted setting, an empty object, or an empty container_unit_list is treated as not provided; it cannot clear existing BCRS settings. If is_bcrs is explicitly false, this setting is ignored. Do not submit total_refundable_container_quantity, which is not a request field.</p>
}
type BatchAddItemResponse struct {
	BaseResponse                          // Common response fields
	Response     BatchAddItemResponseData `json:"response"` // Response data
}
type BatchAddItemResponseData struct {
	TaskId int64 `json:"task_id"` // [Required] <p>The task ID of the batch add item task.</p>
}
type BatchPublishItemToOutletShopRequest struct {
	ItemList []BatchPublishItemToOutletShopRequestItem `json:"item_list"` // [Required] <p>The item list to batch publish to Outlet shop. The list size must be between 1 and 100.</p>
}
type BatchPublishItemToOutletShopRequestItem struct {
	MartItemId   int64        `json:"mart_item_id"`   // [Required] <p>The item ID of the item in the Mart shop.</p>
	OutletShopId int64        `json:"outlet_shop_id"` // [Required] <p>The shop ID of the Outlet shop.</p>
	PublishItem  *PublishItem `json:"publish_item"`   // [Required] <p>The outlet item data to publish.</p>
}
type BatchPublishItemToOutletShopResponse struct {
	BaseResponse                                          // Common response fields
	Response     BatchPublishItemToOutletShopResponseData `json:"response"` // Response data
}
type BatchPublishItemToOutletShopResponseData struct {
	TaskId int64 `json:"task_id"` // [Required] <p>The task ID of the batch publish outlet item task.</p>
}
type BatchUpdateOutletPriceRequest struct {
	ItemList []BatchUpdateOutletPriceRequestItem `json:"item_list"` // [Required] <p>The item list to batch update price. The list size must be between 1 and 100.</p>
}
type BatchUpdateOutletPriceRequestItem struct {
	OutletShopId int64       `json:"outlet_shop_id"` // [Required] <p>The shop ID of the Outlet shop.</p>
	ItemId       int64       `json:"item_id"`        // [Required] <p>The item ID of the item in the Outlet shop.</p>
	PriceList    []ItemPrice `json:"price_list"`     // [Required] <p>The price list of item models. The list size must be at least 1.</p>
}
type BatchUpdateOutletPriceResponse struct {
	BaseResponse                                    // Common response fields
	Response     BatchUpdateOutletPriceResponseData `json:"response"` // Response data
}
type BatchUpdateOutletPriceResponseData struct {
	TaskId int64 `json:"task_id"` // [Required] <p>The task ID of the batch update price task.</p>
}
type BatchUpdateOutletStockRequest struct {
	ItemList []BatchUpdateOutletStockRequestItem `json:"item_list"` // [Required] <p>The item list to batch update stock. The list size must be between 1 and 100.</p>
}
type BatchUpdateOutletStockRequestItem struct {
	OutletShopId int64       `json:"outlet_shop_id"` // [Required] <p>The shop ID of the Outlet shop.</p>
	ItemId       int64       `json:"item_id"`        // [Required] <p>The item ID of the item in the Outlet shop.</p>
	StockList    []ItemStock `json:"stock_list"`     // [Required] <p>The stock list of item models. The list size must be at least 1.</p>
}
type BatchUpdateOutletStockResponse struct {
	BaseResponse                                    // Common response fields
	Response     BatchUpdateOutletStockResponseData `json:"response"` // Response data
}
type BatchUpdateOutletStockResponseData struct {
	TaskId int64 `json:"task_id"` // [Required] <p>The task ID of the batch update stock task.</p>
}
type BcrsSetting struct {
	ContainerUnitList []ContainerUnit `json:"container_unit_list"` // [Required] <p>Container units in one sales pack of this model. Provide at least one entry when submitting BCRS container settings. Each entry describes containers of the same volume. An empty list is treated as not provided and cannot clear existing settings.</p>
}
type BoostItemRequest struct {
	ItemIdList []int64 `json:"item_id_list"` // [Required] Shopee's unique identifier for an item, limit:[1,5]
}
type BoostItemResponse struct {
	BaseResponse                       // Common response fields
	Response     BoostItemResponseData `json:"response"` // Response data
}
type BoostItemResponseData struct {
	FailureList []ResponseDataFailure         `json:"failure_list"` // [Required]
	SuccessList *BoostItemResponseDataSuccess `json:"success_list"` // [Required]
}
type BoostItemResponseDataSuccess struct {
	ItemIdList []int64 `json:"item_id_list"` // [Required] Success item ID.
}
type Brand struct {
	BrandId           int64  `json:"brand_id"`            // [Required] Id of brand.
	OriginalBrandName string `json:"original_brand_name"` // [Required]  Original name of brand.
}
type CalculateQualityAndPreviewRequest struct {
	ProductInfo *ProductInfo `json:"product_info"` // [Required] <p>Item field values. Only fields used by quality calculation are needed.</p>
}
type CalculateQualityAndPreviewResponse struct {
	BaseResponse                                        // Common response fields
	Response     CalculateQualityAndPreviewResponseData `json:"response"` // Response data
}
type CalculateQualityAndPreviewResponseData struct {
	ItemQuality *ItemQuality `json:"item_quality"` // [Required] <p>Listing quality result.</p>
}
type CalculationLogic struct {
	TitleCharCount                   *TitleCharCount                   `json:"title_char_count"`                      // [Required] <p>Title minimum character count.</p>
	TitleNotSpam                     interface{}                       `json:"title_not_spam"`                        // [Required] <p>Title has no keyword spam.</p>
	TitleNotExaggerate               interface{}                       `json:"title_not_exaggerate"`                  // [Required] <p>Title has no exaggerated words.</p>
	TitleContainsProductOrBrand      interface{}                       `json:"title_contains_product_or_brand"`       // [Required] <p>Title contains product type or brand name.</p>
	DescriptionCharCountOrImageCount *DescriptionCharCountOrImageCount `json:"description_char_count_or_image_count"` // [Required] <p>Description minimum characters or images.</p>
	ImageCount                       *ImageCount                       `json:"image_count"`                           // [Required] <p>Minimum image count.</p>
	ImageNotUnfitted                 interface{}                       `json:"image_not_unfitted"`                    // [Required] <p>Images have no unfitted content.</p>
	ImageNotBlurry                   interface{}                       `json:"image_not_blurry"`                      // [Required] <p>Images are not blurry.</p>
	ImageCleanBackground             interface{}                       `json:"image_clean_background"`                // [Required] <p>Images have clean background.</p>
	ImageNotWatermarked              interface{}                       `json:"image_not_watermarked"`                 // [Required] <p>Images have no watermark.</p>
	AttributeMeaningful              interface{}                       `json:"attribute_meaningful"`                  // [Required] <p>Attributes are meaningful.</p>
	VariationMeaningful              interface{}                       `json:"variation_meaningful"`                  // [Required] <p>Variations are meaningful.</p>
	VideoInclude                     interface{}                       `json:"video_include"`                         // [Required] <p>Item includes a video.</p>
}
type Category struct {
	CategoryId           int64  `json:"category_id"`            // [Required] ID for category.
	ParentCategoryId     int64  `json:"parent_category_id"`     // [Required] ID for parent category.
	OriginalCategoryName string `json:"original_category_name"` // [Required] Default name for category.
	DisplayCategoryName  string `json:"display_category_name"`  // [Required] Display name dependent on display name.
	HasChildren          bool   `json:"has_children"`           // [Required] Whether this category has active children category.
}
type CategoryPath struct {
	CategoryId   *int64  `json:"category_id,omitempty"`   // [Optional] <p>The category ID.</p>
	CategoryName *string `json:"category_name,omitempty"` // [Optional] <p>The category name.</p>
	DisplayName  *string `json:"display_name,omitempty"`  // [Optional] <p>The localized display name.</p>
}
type Certification struct {
	CertificationNo     string                `json:"certification_no"`      // [Required] <p>Certification No.</p>
	PermitId            int64                 `json:"permit_id"`             // [Required] <p>Permit ID, get from&nbsp;<span style="font-size:14px;">v2.product.get_product_certification_rule</span></p><br />
	ExpiryDate          *int64                `json:"expiry_date,omitempty"` // [Optional] <p>Expiry timestamp. Required for PH, but not needed for TW.</p>
	CertificationProofs []CertificationProofs `json:"certification_proofs"`  // [Required] <p>An array of proof documents for the certification; each element represents one proof file.&lt;path&gt;&lt;/path&gt;</p>
}
type CertificationCertificationProofs struct {
	FileName string  `json:"file_name"` // [Required] <p>The name of the uploaded certification proof file.</p>
	ImageId  int64   `json:"image_id"`  // [Required] <p>The unique image ID of the certification proof, returned by the image upload API.</p>
	Ratio    float64 `json:"ratio"`     // [Required] <p>image weight/ image height<br /><br />Will be optional in the future; can input 0.75 by default</p>
}
type CertificationInfo struct {
	CertificationList []Certification `json:"certification_list,omitempty"` // [Optional] <p>Array of certification records for the product, each containing type, certificate number, permit ID, and proof documents.</p><p>  </p><p><br /></p>
}
type CertificationInfoCertification struct {
	CertificationNo     string                             `json:"certification_no"`      // [Required] <p>Certification No.</p>
	PermitId            int64                              `json:"permit_id"`             // [Required] <p>Permit ID, get from&nbsp;<span style="font-size:14px;">v2.product.get_product_certification_rule</span></p><br />
	ExpiryDate          *int64                             `json:"expiry_date,omitempty"` // [Optional] <p>Expiry timestamp. Required for PH, but not needed for TW.</p>
	CertificationProofs []CertificationCertificationProofs `json:"certification_proofs"`  // [Required] <p>An array of proof documents for the certification; each element represents one proof file.&lt;path&gt;&lt;/path&gt;</p>
}
type CertificationInfoCertificationCertificationProofs struct {
	ImageId  string  `json:"image_id"`  // [Required] <p>The unique image ID of the certification proof, returned by the image upload API.</p>
	Ratio    float64 `json:"ratio"`     // [Required] <p>image weight/ image height.</p>
	FileName string  `json:"file_name"` // [Required] <p>The name of the uploaded certification proof file.</p>
	ImageUrl string  `json:"image_url"` // [Required] <p>The image url of the proof</p>
}
type CertificationProofs struct {
	ImageId  string  `json:"image_id"`  // [Required] <p>The unique image ID of the certification proof, returned by the image upload API.</p>
	FileName string  `json:"file_name"` // [Required] <p>The name of the uploaded certification proof file.</p>
	Ratio    float64 `json:"ratio"`     // [Required] <p>image weight/ image height<br /><br />Will be optional in the future; can input 0.75 by default</p>
}
type CertificationRule struct {
	CertificationType int64  `json:"certification_type"` // [Required] <p>type of certification; always=1</p>
	IsMandatory       bool   `json:"is_mandatory"`       // [Required] <p>if this type of certification is mandatory for product</p>
	PermitId          int64  `json:"permit_id"`          // [Required]
	Name              string `json:"name"`               // [Required] <p>Permit Type Name</p>
}
type Column struct {
	Measurement          *Measurement       `json:"measurement"`            // [Required] <p>this is the column header which means a kind of measurement<br /></p>
	MeasurementValueList []MeasurementValue `json:"measurement_value_list"` // [Required] <p>the list of measurement value<br /></p>
}
type Comment struct {
	CommentId int64  `json:"comment_id"` // [Required] The identity of comment.
	Comment   string `json:"comment"`    // [Required] The content of the comment.
}
type CommentReply struct {
	Reply      string `json:"reply"`       // [Required] The content of reply.
	Hidden     bool   `json:"hidden"`      // [Required] The comment reply is hidden or not.
	CreateTime int64  `json:"create_time"` // [Required] <p>The time the seller replied to the comment.</p>
}
type CompatibilityInfo struct {
	VehicleInfoList []VehicleInfo `json:"vehicle_info_list"` // [Required]
}
type ComplaintPolicy struct {
	WarrantyTime                *WarrantyTime `json:"warranty_time,omitempty"`                 // [Optional] Value should be in one of ONE_YEAR TWO_YEARS OVER_TWO_YEARS.
	ExcludeEntrepreneurWarranty *bool         `json:"exclude_entrepreneur_warranty,omitempty"` // [Optional] If True means "I exclude warranty complaints for entrepreneur"
	ComplaintAddressId          *int64        `json:"complaint_address_id,omitempty"`          // [Optional]  Address for complaint. Fetch available addresses using v2.logistics.get_address_list, and use address_id returned from it.
	AdditionalInformation       *string       `json:"additional_information,omitempty"`        // [Optional] Additional information for warranty claim. Should be less than 1000 characters.
}
type Component struct {
	ComponentItemId  int64  `json:"component_item_id"`            // [Required] <p>ID of the item that composes this kit model.<br /></p>
	ComponentModelId *int64 `json:"component_model_id,omitempty"` // [Optional] <p>ID of the model that composes this kit model.<br /></p>
	Quantity         int64  `json:"quantity"`                     // [Required] <p>The amount of the item/model that composes this kit model.<br /></p>
	MainComponent    *bool  `json:"main_component,omitempty"`     // [Optional] <p>Whether this item/model is the main component for this kit.</p><p>One kit item can only have one item/model as main component.</p>
}
type Config struct {
	QualityLevel int64 `json:"quality_level"` // [Required] <p>Quality level this metric belongs to. QUALITY_LEVEL_NONE means it is excluded from quality level calculation.</p><pre>QUALITY_LEVEL_NONE = 0; // not calculated yet<br />QUALITY_LEVEL_TO_BE_IMPROVED = 1;<br />QUALITY_LEVEL_QUALIFIED = 2;<br />QUALITY_LEVEL_EXCELLENT = 3;</pre>
	SkipCheck    bool  `json:"skip_check"`    // [Required] <p>The metric always passes if true.</p>
}
type ContainerUnit struct {
	QuantityPerPack int64 `json:"quantity_per_pack"` // [Required] <p>Number of containers of this volume in one sales pack. Required for each submitted container unit. Use a non-negative integer; applicable BCRS quantity limits are validated by the service.</p>
	Volume          int64 `json:"volume"`            // [Required] <p>Volume of each beverage container in millilitres (ml). Required for each submitted container unit. Use a non-negative integer; applicable BCRS volume limits are validated by the service.</p>
}
type Cssps struct {
	SspId         *int64                     `json:"ssp_id,omitempty"`         // [Optional] <p>The ID of the Standardized Shop Product (SSP).</p>
	CsspId        *int64                     `json:"cssp_id,omitempty"`        // [Optional] <p>The ID of the country-specific Standardized Shop Product (CSSP).</p>
	Title         *string                    `json:"title,omitempty"`          // [Optional] <p>The display title of the CSSP returned by the search.</p>
	Images        []string                   `json:"images,omitempty"`         // [Optional] <p>Image identifiers associated with the SSP or CSSP.</p>
	TierIndices   []int64                    `json:"tier_indices,omitempty"`   // [Optional] <p>The tier option indices identifying the CSSP variation.</p>
	Desc          *string                    `json:"desc,omitempty"`           // [Optional] <p>The CSSP description.</p>
	BrandId       *int64                     `json:"brand_id,omitempty"`       // [Optional] <p>The brand ID.</p>
	Attributes    []SspInfoAttributes        `json:"attributes,omitempty"`     // [Optional] <p>The attributes associated with the SSP or CSSP.</p>
	TierVariation []ProductInfoTierVariation `json:"tier_variation,omitempty"` // [Optional] <p>The tier variation definitions.</p>
	BrandName     *string                    `json:"brand_name,omitempty"`     // [Optional] <p>The brand name.</p>
}
type DangerousGoodsEdit struct {
	IsLocked          bool          `json:"is_locked"`           // [Required] <p>Whether the field is locked and cannot be edited.</p>
	Tip               string        `json:"tip"`                 // [Required] <p>Transify key of the lock reason. Empty string when not locked.</p>
	Placeholders      *Placeholders `json:"placeholders"`        // [Required] <p>Values for the placeholders in tip. Map key is the placeholder name.</p>
	IsSspLock         bool          `json:"is_ssp_lock"`         // [Required] <p>Whether the lock is caused by SSP.</p>
	NoticeTransifyKey string        `json:"notice_transify_key"` // [Required] <p>Transify key of the notice.</p>
	NoticeLink        string        `json:"notice_link"`         // [Required] <p>Link of the notice.</p>
}
type Data struct {
	StandardiseVariationList []StandardiseVariation `json:"standardise_variation_list"` // [Required] <p>standardized tier variation tree<br /></p>
}
type DeboostDetails struct {
	ViolationType     string              `json:"violation_type"`     // [Required] <p>Violation types defined by Shopee.&nbsp;Applicable values:&nbsp;</p><p>Prohibited Listing</p><p>Counterfeit and IP Infringement</p><p>Spam</p><p>Inappropriate Image</p><p>Insufficient Information</p><p>Mall Listing Improvement</p><p>Other Listing Improvement<br /></p>
	ViolationReason   string              `json:"violation_reason"`   // [Required] <p>The reason for violation.<br /></p>
	Suggestion        string              `json:"suggestion"`         // [Required] <p>Shopee provides you with suggestions for modifying items.<br /></p>
	SuggestedCategory []SuggestedCategory `json:"suggested_category"` // [Required]
	FixDeadlineTime   int64               `json:"fix_deadline_time"`  // [Required] <p>Action required deadline. Empty if no deadline.</p>
	UpdateTime        int64               `json:"update_time"`        // [Required] <p>Latest update time.<br /></p>
}
type DeleteItemRequest struct {
	ItemId int64 `json:"item_id"` // [Required] The identity of product item.
}
type DeleteItemResponse struct {
	BaseResponse        // Common response fields
	DebugMessage string `json:"debug_message,omitempty"` //
}
type DeleteModelRequest struct {
	ItemId  int64 `json:"item_id"`  // [Required] ID of item.
	ModelId int64 `json:"model_id"` // [Required] ID of model.
}
type DeleteModelResponse struct {
	BaseResponse        // Common response fields
	DebugMessage string `json:"debug_message,omitempty"` //
}
type DescriptionCharCountOrImageCount struct {
	MinWordCount  int64 `json:"min_word_count"`  // [Required] <p>Minimum characters.</p>
	MinImageCount int64 `json:"min_image_count"` // [Required] <p>Minimum images.</p>
}
type DescriptionInfo struct {
	ExtendedDescription *ExtendedDescription `json:"extended_description"` // [Required] <p>If description_type is extended , Description information should be set by this field.<br /></p>
}
type DescriptionInfoExtendedDescription struct {
	FieldList []ExtendedDescriptionField `json:"field_list"` // [Required] <p>Field of extended description.<br /></p>
}
type DescriptionLimit struct {
	DescriptionLengthMin           int64   `json:"description_length_min"`             // [Required] <p>Item description length min limit.<br /></p>
	DescriptionLengthMax           int64   `json:"description_length_max"`             // [Required] <p>length max limit for item extended description text part.<br /></p>
	DescriptionTextLengthMin       int64   `json:"description_text_length_min"`        // [Required] <p>length min limit for item extended description text part, when one of the minimum limits for image and text is reached, the item can be added or updated successfully.<br /></p>
	DescriptionTextLengthMax       int64   `json:"description_text_length_max"`        // [Required] length max limit for item extended description text part
	DescriptionImageNumMin         int64   `json:"description_image_num_min"`          // [Required] <p>length min limit for item extended description image num, when one of the minimum limits for image and text is reached, the item can be added or updated successfully.</p>
	DescriptionImageNumMax         int64   `json:"description_image_num_max"`          // [Required] <p>length max limit for item extended description image num.</p>
	DescriptionImageWidthMin       int64   `json:"description_image_width_min"`        // [Required] <p>length min limit for item extended description image width.</p>
	DescriptionImageHeightMin      int64   `json:"description_image_height_min"`       // [Required] <p>length min limit for item extended description image hight.</p>
	DescriptionImageAspectRatioMin float64 `json:"description_image_aspect_ratio_min"` // [Required] <p>length min limit for item extended description image aspect ( aspect_ratio= image width / image hight ).</p>
	DescriptionImageAspectRatioMax float64 `json:"description_image_aspect_ratio_max"` // [Required] <p>length max limit for item extended description image aspect ( aspect_ratio= image width / image hight ).</p>
}
type Dimension struct {
	PackageHeight int64 `json:"package_height"` // [Required] <p>The height of package for this model, the unit is CM.<br /></p>
	PackageLength int64 `json:"package_length"` // [Required] <p>The length of package for this model, the unit is CM.<br /></p>
	PackageWidth  int64 `json:"package_width"`  // [Required] <p>The width of package for this model, the unit is CM.<br /></p>
}
type DimensionLimit struct {
	DimensionMandatory bool `json:"dimension_mandatory"` // [Required] <p>Whether dimension is mandatory or not for the category.</p>
}
type DirectItem struct {
	DirectShopId int64 `json:"direct_shop_id"` // [Required] <p>Id of direct shop.</p>
	DirectItemId int64 `json:"direct_item_id"` // [Required] <p>Item id of direct shop.</p>
}
type DirectItemPrice struct {
	ShopId             int64            `json:"shop_id"`               // [Required] <p>Id of direct shop.</p>
	Region             string           `json:"region"`                // [Required] <p>Region of direct shop.</p>
	HiddenPrice        float64          `json:"hidden_price"`          // [Required]
	ItemModelPriceList []ItemModelPrice `json:"item_model_price_list"` // [Required]
}
type ExtendedDescription struct {
	FieldList []Field `json:"field_list"` // [Required] <p>Field of extended description.<br /></p>
}
type ExtendedDescriptionField struct {
	FieldType DescriptionElementFieldType `json:"field_type"` // [Required] <p>Type of extended description field. See Data Definition- description_field_type (text , image).<br /></p>
	Text      string                      `json:"text"`       // [Required] <p>If field_type is text, text information will be returned through this field.<br /></p>
	ImageInfo *FieldImageInfo             `json:"image_info"` // [Required] <p>If field_type is image, image will be returned through this field.<br /></p>
}
type ExtendedDescriptionLimit struct {
	DescriptionTextLengthMin       int64   `json:"description_text_length_min"`        // [Required] length min limit for item extended description text part
	DescriptionTextLengthMax       int64   `json:"description_text_length_max"`        // [Required] length max limit for item extended description text part
	DescriptionImageNumMin         int64   `json:"description_image_num_min"`          // [Required] length min limit for item extended description image num
	DescriptionImageNumMax         int64   `json:"description_image_num_max"`          // [Required] length max limit for item extended description image num
	DescriptionImageWidthMin       int64   `json:"description_image_width_min"`        // [Required] length min limit for item extended description image width
	DescriptionImageHeightMin      int64   `json:"description_image_height_min"`       // [Required] length min limit for item extended description image hight
	DescriptionImageAspectRatioMin float64 `json:"description_image_aspect_ratio_min"` // [Required] length min limit for item extended description image aspect  (image width / image hight )
	DescriptionImageAspectRatioMax float64 `json:"description_image_aspect_ratio_max"` // [Required] length max limit for item extended description image aspect (image width / image hight )
}
type Failures struct {
	ShopId  int64 `json:"shop_id"`  // [Required] <p>The shop ID</p>
	ItemId  int64 `json:"item_id"`  // [Required] <p>The item ID of the item in the shop.</p>
	ModelId int64 `json:"model_id"` // [Required] <p>The model ID of the model in the shop.</p>
}
type Field struct {
	FieldType DescriptionElementFieldType `json:"field_type"`           // [Required] <p>Type of extended description field. See Data Definition- description_field_type (text , image).<br /></p>
	Text      string                      `json:"text"`                 // [Required] <p>If field_type is text, text information will be set by this field.<br /></p>
	ImageInfo *ImageInfo                  `json:"image_info,omitempty"` // [Optional] <p>If field_type is image, image will be set by this field.<br /></p>
}
type FieldImageInfo struct {
	ImageUrl string `json:"image_url"` // [Required] URL of image
	ImageId  string `json:"image_id"`  // [Required]
}
type GenerateKitImageRequest struct {
	ComponentList []RequestComponent `json:"component_list"` // [Required] <p>Please send up until 9 components.</p>
}
type GenerateKitImageResponse struct {
	BaseResponse                              // Common response fields
	Response     GenerateKitImageResponseData `json:"response"` // Response data
}
type GenerateKitImageResponseData struct {
	KitImage string `json:"kit_image"` // [Required] <p>generated kit image</p>
}
type GetAitemByPitemIdRequest struct {
	PitemId int64 `json:"pitem_id" url:"pitem_id"` // [Required] <p>ID of item under SIP Primary Shop.</p>
}
type GetAitemByPitemIdResponse struct {
	BaseResponse                               // Common response fields
	Response     GetAitemByPitemIdResponseData `json:"response"`                // Response data
	DebugMessage string                        `json:"debug_message,omitempty"` //
}
type GetAitemByPitemIdResponseData struct {
	AitemList []Aitem `json:"aitem_list"` // [Required]
}
type GetAllVehicleListRequest struct {
	Language *string `json:"language,omitempty" url:"language,omitempty"` // [Optional] <p>If language is not uploaded, the default language=en, the following are the languages supported by different markets SG: en ; MY: en / ms-my / zh-hans ; TH: en / th ; VN: en / vi ; PH: en ; TW: en / zh-hant ; ID: en / id ; BR: en / pt-br ; MX: en / es-mx ; CO: en/es-CO ; CL: en/es-CL. Note: For markets that have already launched global tree, Crossboard shop only support returning en and zh-hans language data<br /></p>
	Offset   *int64  `json:"offset,omitempty" url:"offset,omitempty"`     // [Optional] <p>Specifies the starting entry of data to return in the current call. Default is 0, if data is more than one page, the offset can be some entry to start next call.<br /></p>
	PageSize int64   `json:"page_size" url:"page_size"`                   // [Required] <p>The size of one page. Max=100</p>
}
type GetAllVehicleListResponse struct {
	BaseResponse                               // Common response fields
	Response     GetAllVehicleListResponseData `json:"response"` // Response data
}
type GetAllVehicleListResponseData struct {
	VehicleList []Vehicle `json:"vehicle_list"`  // [Required]
	HasNextPage bool      `json:"has_next_page"` // [Required] <p>This is to indicate whether the item list is more than one page. If this value is true, you may want to continue to check next page to retrieve the rest of items.<br /></p>
	NextOffset  int64     `json:"next_offset"`   // [Required] <p>If has_next_page is true, this value need set to next request offset<br /></p>
}
type GetBatchTaskResultRequest struct {
	TaskId   int64 `json:"task_id"`   // [Required] <p>The task ID to query.</p>
	TaskType int64 `json:"task_type"` // [Required] <p>The task type. 1: price; 2: stock; 3: publish outlet; 4: add item.</p>
}
type GetBatchTaskResultResponse struct {
	BaseResponse                                // Common response fields
	Response     GetBatchTaskResultResponseData `json:"response"` // Response data
}
type GetBatchTaskResultResponseData struct {
	PublishStatus int64                                  `json:"publish_status"` // [Required] <p>The publish status. 1: ongoing; 2: finished.</p>
	SuccessList   []Failures                             `json:"success_list"`   // [Required] <p>The batch task success records.</p>
	FailedList    []GetBatchTaskResultResponseDataFailed `json:"failed_list"`    // [Required] <p>The batch task failed records.</p>
}
type GetBatchTaskResultResponseDataFailed struct {
	ShopId       int64  `json:"shop_id"`       // [Required] <p>The shop ID</p>
	ItemId       int64  `json:"item_id"`       // [Required] <p>The item ID of the item in the shop.</p>
	ModelId      int64  `json:"model_id"`      // [Required] <p>The model ID of the model in the shop.</p>
	FailedReason string `json:"failed_reason"` // [Required] <p>The failed reason.</p>
}
type GetBoostedListResponse struct {
	BaseResponse                            // Common response fields
	Response     GetBoostedListResponseData `json:"response"` // Response data
}
type GetBoostedListResponseData struct {
	ItemList []GetBoostedListResponseDataItem `json:"item_list"` // [Required]
}
type GetBoostedListResponseDataItem struct {
	ItemId         int64 `json:"item_id"`          // [Required] Shopee's unique identifier for an item
	CoolDownSecond int64 `json:"cool_down_second"` // [Required] Remain cool down time
}
type GetCommentRequest struct {
	CommentId *int64  `json:"comment_id,omitempty" url:"comment_id,omitempty"` // [Optional] The identity of comment.
	Cursor    *string `json:"cursor,omitempty" url:"cursor,omitempty"`         // [Optional] Specifies the starting entry of data to return in the current call. Default is "". If data is more than one page, the offset can be some entry to start next call.
	ItemId    *int64  `json:"item_id,omitempty" url:"item_id,omitempty"`       // [Optional] The identity of product item.
	PageSize  int64   `json:"page_size" url:"page_size"`                       // [Required] Each result set is returned as a page of entries. Use the "page_size" filters to control the maximum number of entries to retrieve per page (i.e., per call). This integer value is used to specify the maximum number of entries to return in a single "page" of data. The limit of page_size if between 1 and 100.
}
type GetCommentResponse struct {
	BaseResponse                        // Common response fields
	Response     GetCommentResponseData `json:"response"` // Response data
}
type GetCommentResponseData struct {
	More            bool          `json:"more"`              // [Required] <p>This is to indicate whether the comment list is more than one page. If this value is true, you may want to continue to check next page to retrieve the rest of comments. But only respond 500 comments at most through OpenAPI, if there are more than 500, this field "more" also respond "true".</p>
	ItemCommentList []ItemComment `json:"item_comment_list"` // [Required] The comment data list of the items.
	NextCursor      string        `json:"next_cursor"`       // [Required] If more is true, you should pass the next_cursor in the next request as cursor. The value of next_cursor will be empty string when more is false.
}
type GetDirectItemListRequest struct {
	MainItemId []int64 `json:"main_item_id" url:"main_item_id"` // [Required] <p>Item id of main shop.</p>
}
type GetDirectItemListResponse struct {
	BaseResponse                               // Common response fields
	Response     GetDirectItemListResponseData `json:"response"` // Response data
}
type GetDirectItemListResponseData struct {
	List []GetDirectItemListResponseDataList `json:"list"` // [Required]
}
type GetDirectItemListResponseDataList struct {
	MainItemId     int64        `json:"main_item_id"`     // [Required] <p>Item id of main shop.</p>
	DirectItemList []DirectItem `json:"direct_item_list"` // [Required]
}
type GetDirectShopRecommendedPriceRequest struct {
	CategoryId           *int64                                      `json:"category_id,omitempty" url:"category_id,omitempty"`                         // [Optional] <pre>Main_item's category.</pre>
	DirectShopRegions    []string                                    `json:"direct_shop_regions" url:"direct_shop_regions"`                             // [Required] <p>Direct shop regions.</p>
	EnabledChannelIdList []int64                                     `json:"enabled_channel_id_list,omitempty" url:"enabled_channel_id_list,omitempty"` // [Optional] <p>direct shop enabled channel</p>
	MainItemId           int64                                       `json:"main_item_id" url:"main_item_id"`                                           // [Required]
	ModelList            []GetDirectShopRecommendedPriceRequestModel `json:"model_list,omitempty" url:"model_list,omitempty"`                           // [Optional] <p>Main model model info.</p>
}
type GetDirectShopRecommendedPriceRequestModel struct {
	ModelId    *int64   `json:"model_id,omitempty"`    // [Optional] <p>Id of main model.</p>
	TierIndex  []int64  `json:"tier_index,omitempty"`  // [Optional] <p>Tier index of main model. Index starts from 0.</p><p><br /></p>
	InputPrice *int64   `json:"input_price,omitempty"` // [Optional]
	Weight     *float64 `json:"weight,omitempty"`      // [Optional]
}
type GetDirectShopRecommendedPriceResponse struct {
	BaseResponse                                           // Common response fields
	Response     GetDirectShopRecommendedPriceResponseData `json:"response"` // Response data
}
type GetDirectShopRecommendedPriceResponseData struct {
	DirectItemPrice []DirectItemPrice `json:"direct_item_price"` // [Required]
}
type GetImageCategoryRequest struct {
	ImageList []string `json:"image_list" url:"image_list"`               // [Required]
	ItemId    *uint64  `json:"item_id,omitempty" url:"item_id,omitempty"` // [Optional] <pre>0 when creating</pre>
}
type GetImageCategoryResponse struct {
	BaseResponse                              // Common response fields
	Response     GetImageCategoryResponseData `json:"response"` // Response data
}
type GetImageCategoryResponseData struct {
	ImageCategoryList []ImageCategory `json:"image_category_list"` // [Required]
}
type GetItemBaseInfoRequest struct {
	ItemIdList          []int64 `json:"item_id_list" url:"item_id_list"`                                       // [Required] item_id list; limit [0,50]
	NeedComplaintPolicy *bool   `json:"need_complaint_policy,omitempty" url:"need_complaint_policy,omitempty"` // [Optional] if true will response complaint_policy
	NeedTaxInfo         *bool   `json:"need_tax_info,omitempty" url:"need_tax_info,omitempty"`                 // [Optional] if true will response tax_info
}
type GetItemBaseInfoResponse struct {
	BaseResponse                             // Common response fields
	Response     GetItemBaseInfoResponseData `json:"response"`                // Response data
	DebugMessage string                      `json:"debug_message,omitempty"` //
}
type GetItemBaseInfoResponseData struct {
	ItemList        []GetItemBaseInfoResponseDataItem   `json:"item_list"`        // [Required]
	ComplaintPolicy *ComplaintPolicy                    `json:"complaint_policy"` // [Required]  Complaint policy.Only returned for local PL sellers, and need_complaint_policy in request is true.
	TaxInfo         *GetItemBaseInfoResponseDataTaxInfo `json:"tax_info"`         // [Required] Tax information
	DescriptionInfo *GlobalItemDescriptionInfo          `json:"description_info"` // [Required] New description  field. Only whitelist sellers can use it.
	DescriptionType DescriptionType                     `json:"description_type"` // [Required] Type of description : values: See Data Definition- description_type (normal , extended).
	StockInfoV2     *ResponseDataStockInfoV2            `json:"stock_info_v2"`    // [Required] <p>new stock object<br /></p>
}
type GetItemBaseInfoResponseDataItem struct {
	ItemId                 int64                              `json:"item_id"`                  // [Required] Shopee's unique identifier for an item.
	CategoryId             int64                              `json:"category_id"`              // [Required] Shopee's unique identifier for a category.
	ItemName               string                             `json:"item_name"`                // [Required] Name of the item in local language.
	Description            string                             `json:"description"`              // [Required] if description_type is normal , Description information will be returned through this field，else description will be empty
	ItemSku                string                             `json:"item_sku"`                 // [Required] An item SKU (stock keeping unit) is an identifier defined by a seller, sometimes called parent SKU. Item SKU can be assigned to an item in Shopee Listings.
	CreateTime             int64                              `json:"create_time"`              // [Required] Timestamp that indicates the date and time that the item was created.
	UpdateTime             int64                              `json:"update_time"`              // [Required] Timestamp that indicates the last time that there was a change in value of the item, such as price/stock change.
	AttributeList          []ItemAttribute                    `json:"attribute_list"`           // [Required]
	PriceInfo              []ItemPriceInfo                    `json:"price_info"`               // [Required] If the item has models, price_info will not be returned. Please get the price of each model through the get_model_list api
	Image                  *Images                            `json:"image"`                    // [Required]
	Weight                 string                             `json:"weight"`                   // [Required] <p>The weight of this item, the unit is KG.</p><p>If set the weight of models under this item, will return the max weight of all models during the switching period to ensure system compatibility, please switch to call v2.product.get_model_list to get the weight of models.</p>
	Dimension              *Dimension                         `json:"dimension"`                // [Required] <p>The dimension of this item.</p><p>If set the dimension of models under this item, will return the dimension with largest volume calculated by height*length*width during the switching period to ensure system compatibility, please switch to call v2.product.get_model_list to get the dimension of models.</p>
	LogisticInfo           []ItemLogisticInfo                 `json:"logistic_info"`            // [Required] The logistics list.
	PreOrder               *ItemPreOrder                      `json:"pre_order"`                // [Required]
	Wholesales             []Wholesales                       `json:"wholesales"`               // [Required] The wholesales tier list.
	Condition              string                             `json:"condition"`                // [Required] Is it second-hand.
	SizeChart              string                             `json:"size_chart"`               // [Required] Url of size chart image.
	ItemStatus             ItemStatus                         `json:"item_status"`              // [Required] <p>Enumerated type that defines the current status of the item. Applicable values: NORMAL, BANNED, UNLIST,&nbsp;<b><font color="#c24f4a" style>SELLER_DELETE, SHOPEE_DELETE, REVIEWING</font></b>.<br /></p>
	Deboost                string                             `json:"deboost"`                  // [Required] <p>If deboost is true, means that the item's search ranking is lowered.<br /></p>
	HasModel               bool                               `json:"has_model"`                // [Required] Does it contain model.
	DefaultModelId         int64                              `json:"default_model_id"`         // [Required] <p>default model id</p>
	HasPromotion           bool                               `json:"has_promotion"`            // [Required] <p>Indicates whether the item is currently under any ongoing promotion.</p>
	VideoInfo              []GlobalItemVideo                  `json:"video_info"`               // [Required] Info of video list.
	Brand                  *Brand                             `json:"brand"`                    // [Required]
	ItemDangerous          int64                              `json:"item_dangerous"`           // [Required] This field is only applicable for local sellers in Indonesia and Malaysia. Use this field to identify whether a product is a dangerous product. 0 for non-dangerous product and 1 for dangerous product. For more information, please visit the market's respective Seller Education Hub.
	GtinCode               string                             `json:"gtin_code"`                // [Required] <p>gtin code for br region, will return this code only item has default model</p><p><br /></p><p>Note: gtin_code = "00" means that this item is&nbsp;“Item without GTIN”<br /></p>
	SizeChartId            int64                              `json:"size_chart_id"`            // [Required] <p>id of new size chart.<br /></p>
	MedicineId             int64                              `json:"medicine_id"`              // [Required] <p>[For ID、TH、MY local sellers] as a unique identifier for each standardized medicine.</p>
	PromotionImage         *Images                            `json:"promotion_image"`          // [Required]
	CompatibilityInfo      *CompatibilityInfo                 `json:"compatibility_info"`       // [Required]
	ScheduledPublishTime   int64                              `json:"scheduled_publish_time"`   // [Required] <p>Scheduled publish time of this item.</p>
	AuthorisedBrandId      int64                              `json:"authorised_brand_id"`      // [Required] <p>ID of authorised reseller brand.<br /></p>
	SspId                  int64                              `json:"ssp_id"`                   // [Required] <p>Shopee's unique identifier for Shopee&nbsp;Standard Product.<br /></p>
	IsFulfillmentByShopee  bool                               `json:"is_fulfillment_by_shopee"` // [Required] <p>return true if the item only has a default model and it is FBS model</p>
	Tag                    *Tag                               `json:"tag"`                      // [Required]
	PurchaseLimitInfo      *PurchaseLimitInfo                 `json:"purchase_limit_info"`      // [Required] <p>purchase limit info</p>
	CertificationInfo      *ResponseDataItemCertificationInfo `json:"certification_info"`       // [Required] <p>For PH product certification input<br />Required for some category and attribute option</p>
	ComplaintPolicy        *ItemComplaintPolicy               `json:"complaint_policy"`         // [Required]
	DescriptionInfo        *GlobalItemDescriptionInfo         `json:"description_info"`         // [Required]
	DescriptionType        DescriptionType                    `json:"description_type"`         // [Required]
	PromotionId            interface{}                        `json:"promotion_id"`             // [Required]
	StockInfoV2            *StockInfoV2                       `json:"stock_info_v2"`            // [Required]
	TaxInfo                *ItemTaxInfo                       `json:"tax_info"`                 // [Required]
	ConfirmAnvisaExemption bool                               `json:"confirm_anvisa_exemption"` // [Required]
}
type GetItemBaseInfoResponseDataTaxInfo struct {
	Ncm               string         `json:"ncm"`                 // [Required] <p>Mercosur Common Nomenclature, it is a convention between Mercosur member countries to easily recognize goods, services and productive factors negotiated among themselves.(BR region)</p><p><br /></p><p>Note: ncm = "00" means that this item doesn't have a NCM.</p>
	DiffStateCfop     string         `json:"diff_state_cfop"`     // [Required] Tax Code of Operations and Installments for orders that seller and buyer are in different states. It identifies a specific operation by category at the time of issuing the invoice. (BR region)
	Csosn             string         `json:"csosn"`               // [Required] Code of Operation Status – Simples Nacional, code for company operations to identify the origin of the goods and the taxation regime of the operations. (BR region)
	Origin            string         `json:"origin"`              // [Required] Product source, domestic or foreig (BR region)
	Cest              string         `json:"cest"`                // [Required] <p>Tax Replacement Specifying Code (CEST), to separate within the same NCM products that do or do not have ICMS tax substitution. (BR region)<br /></p><p><br /></p><p>Note: cest = "00" means that this item doesn't have a CEST.<br /></p>
	MeasureUnit       string         `json:"measure_unit"`        // [Required] (BR region)
	InvoiceOption     InvoiceOption  `json:"invoice_option"`      // [Required] Value shuold be one of NO_INVOICES VAT_MARGIN_SCHEME_INVOICES VAT_INVOICES NON_VAT_INVOICES and if value is NON_VAT_INVOICE vat_rate should be null (PL region)
	VatRate           string         `json:"vat_rate"`            // [Required] Value should be one of 0% 5% 8% 23% NO_VAT_RATE (PL region)
	HsCode            string         `json:"hs_code"`             // [Required] HS Code (Only for IN region)
	TaxCode           string         `json:"tax_code"`            // [Required] Tax Code (Only for IN region)
	TaxType           TaxType        `json:"tax_type"`            // [Required] <p>tax_type only for TW whitelist shop. Shopee will referred Tax type when substitute sellers for issuing e-receipts to buyers. All variations share the same tax type. The meaning of value:&nbsp;</p><p>0: no tax type</p><p>1: tax-able</p><p>2: tax-free<br /></p>
	Pis               string         `json:"pis"`                 // [Required] <p>Only for BR shop.</p><p>PIS - Programa de Integração Social (Social Integration Program). It is a government tax to collect resources for the payment of unemployment insurance and other employee related rights.</p><p>PIS % - the tax applied to this product</p>
	Cofins            string         `json:"cofins"`              // [Required] <p>Only for BR shop.<br /></p><p>COFINS – Contribuição para Financiamento da Seguridade Social (Contribution for Social Security Funding). It&nbsp;is a government tax to collect resources for public health system and social security.</p><p>COFINS&nbsp;% - the tax applied to this product</p>
	IcmsCst           string         `json:"icms_cst"`            // [Required] <p>Only for BR shop.<br /></p><p>ICMS - Imposto sobre Circulação de Mercadorias e Serviços (Circulation of Goods and Services Tax).&nbsp;</p><p>CST - Código da Situação Tributária (Tax Situation Code) is represented by a combination of 3 numbers with the purpose of demonstrating the origin of a product and determining the form of taxation that will apply to it. Therefore, each digit in the CST Table has a specific meaning: the first digit indicates the origin of the operation, the second digit represents the ICMS taxation on the operation and the third digit provides additional information about the form of taxation.</p>
	PisCofinsCst      string         `json:"pis_cofins_cst"`      // [Required] <p>Only for BR shop.</p><p>The CST PIS/Cofins is a code on the Electronic Invoice (NF-e) that identifies the tax situation of PIS (Programa de Integração Social) and Cofins (Contribuição para o Financiamento da Seguridade Social) in sales of goods.</p>
	FederalStateTaxes string         `json:"federal_state_taxes"` // [Required] <p>Only for BR shop.</p><p>Enter the total percentage of the combination of federal, state, and municipal taxes, using up to two decimals.</p>
	OperationType     OperationType  `json:"operation_type"`      // [Required] <p>Only for BR shop.</p><p>1: Retailer</p><p>2: Manufacturer</p>
	ExTipi            string         `json:"ex_tipi"`             // [Required] <p>Only for BR shop.<br /></p><p>The EXTIPI field in the NF-e (Nota Fiscal Eletrônica) is used to indicate if there's an exception to the IPI (Imposto sobre Produtos Industrializados) tax rate for a specific product.</p>
	FciNum            string         `json:"fci_num"`             // [Required] <p>Only for BR shop.<br /></p><p>The FCI Control Number is a unique identifier assigned to each import FCI (Import Content Form). It's mandatory on the corresponding NF-e (electronic invoice) to ensure compliance with Brazilian import tax regulations.</p>
	RecopiNum         string         `json:"recopi_num"`          // [Required] <p>Only for BR shop.</p><p>RECOPI NACIONAL is a Brazilian government system that facilitates the registration and management of tax-exempt operations involving paper destined for printing books, newspapers, and periodicals (known as "papel imune" in Portuguese).</p>
	AdditionalInfo    string         `json:"additional_info"`     // [Required] <p>Only for BR shop.</p><p>Include relevant information to display on Invoice.</p>
	GroupItemInfo     *GroupItemInfo `json:"group_item_info"`     // [Required] <p>Only for BR shop.</p><p>Required if the item is a group item.</p>
	ExportCfop        string         `json:"export_cfop"`         // [Required] <p>7101 - for sales of self-produced goods</p><p>7102 - resale of third-party goods</p><p><br /></p><p>a tax code used in Brazil to classify and identify the nature of goods or services transactions for tax purposes. This is used for goods export to other counties</p>
}
type GetItemContentDiagnosisResultRequest struct {
	ItemIdList interface{} `json:"item_id_list"` // [Required] <p>item_id list; limit [1,48]</p>
}
type GetItemContentDiagnosisResultResponse struct {
	BaseResponse                                           // Common response fields
	Response     GetItemContentDiagnosisResultResponseData `json:"response"` // Response data
}
type GetItemContentDiagnosisResultResponseData struct {
	SuccessItemList []SuccessItem         `json:"success_item_list"` // [Required]
	FailureItemList []ResponseDataFailure `json:"failure_item_list"` // [Required]
}
type GetItemExtraInfoRequest struct {
	ItemIdList []int64 `json:"item_id_list" url:"item_id_list"` // [Required]  item_id list, limit [0,50]
}
type GetItemExtraInfoResponse struct {
	BaseResponse                              // Common response fields
	Response     GetItemExtraInfoResponseData `json:"response"`                // Response data
	DebugMessage string                       `json:"debug_message,omitempty"` //
}
type GetItemExtraInfoResponseData struct {
	ItemList []GetItemExtraInfoResponseDataItem `json:"item_list"` // [Required] extra info of item list.
}
type GetItemExtraInfoResponseDataItem struct {
	ItemId       int64   `json:"item_id"`       // [Required] Shopee's unique identifier for an item.
	Sale         int64   `json:"sale"`          // [Required] The sales volume of item.
	Views        int64   `json:"views"`         // [Required] The page view of item.
	Likes        int64   `json:"likes"`         // [Required] The collection number of item.
	RatingStar   float64 `json:"rating_star"`   // [Required] The rating star scores of this item.
	CommentCount int64   `json:"comment_count"` // [Required] Count of comments for the item.
}
type GetItemLimitRequest struct {
	CategoryId *int64 `json:"category_id,omitempty" url:"category_id,omitempty"` // [Optional] <p>Shopee's unique identifier for a category.<br /></p>
}
type GetItemLimitResponse struct {
	BaseResponse                          // Common response fields
	Response     GetItemLimitResponseData `json:"response"`                // Response data
	DebugMessage string                   `json:"debug_message,omitempty"` //
	GtinLimit    *GtinLimit               `json:"gtin_limit,omitempty"`    //
}
type GetItemLimitResponseData struct {
	PriceLimit                        *PriceLimit                 `json:"price_limit"`                          // [Required]
	WholesalePriceThresholdPercentage *StockLimit                 `json:"wholesale_price_threshold_percentage"` // [Required]
	StockLimit                        *StockLimit                 `json:"stock_limit"`                          // [Required]
	ItemNameLengthLimit               *StockLimit                 `json:"item_name_length_limit"`               // [Required]
	ItemImageCountLimit               *StockLimit                 `json:"item_image_count_limit"`               // [Required]
	ItemDescriptionLengthLimit        *StockLimit                 `json:"item_description_length_limit"`        // [Required]
	TierVariationNameLengthLimit      *StockLimit                 `json:"tier_variation_name_length_limit"`     // [Required]
	TierVariationOptionLengthLimit    *StockLimit                 `json:"tier_variation_option_length_limit"`   // [Required]
	ItemCountLimit                    *ItemCountLimit             `json:"item_count_limit"`                     // [Required]
	ExtendedDescriptionLimit          *ExtendedDescriptionLimit   `json:"extended_description_limit"`           // [Required]
	DtsLimit                          *ResponseDataDtsLimit       `json:"dts_limit"`                            // [Required]
	WeightLimit                       *WeightLimit                `json:"weight_limit"`                         // [Required]
	DimensionLimit                    *DimensionLimit             `json:"dimension_limit"`                      // [Required]
	SizeChartLimit                    *ResponseDataSizeChartLimit `json:"size_chart_limit"`                     // [Required]
	GtinLimit                         *GtinLimit                  `json:"gtin_limit"`                           // [Required]
}
type GetItemListByContentDiagnosisRequest struct {
	IssueType    []int64      `json:"issue_type,omitempty"`    // [Optional] <p>Item's content issue. Applicable values:&nbsp;</p><p>1: TOO_FEW_IMAGES<br />2: WRONG_CATEGORY<br />3: TOO_FEW_ATTRIBUTES_FOR_QUALIFIED<br />4: LACK_OF_SIZE_CHART<br />5: LACK_OF_STANDARD_VARIATION<br />6: LACK_BRAND<br />7: TOO_SHORT_DESCRIPTION<br />8: TOO_SHORT_OR_TOO_LONG_NAME<br />9: WRONG_WEIGHT<br />10: LACK_OF_VIDEO<br />11: TOO_FEW_ATTRIBUTES_FOR_EXCELLENT</p><p><br /></p><p>If you need to pass both quality_level and issue_type, the logic are as follows:<br />- When quality_level is 1, issue_type can only be 1, 2, 3, 4, 5<br />- When quality_level is 2, issue_type can only be 6, 7, 8, 9, 10, 11<br />- When quality_level is 3, issue_type can only be empty</p>
	Offset       *string      `json:"offset,omitempty"`        // [Optional] <p>Specifies the starting entry of data to return in the current call. Default is empty. if data is more than one page, the offset can be some entry to start next call.</p>
	PageSize     interface{}  `json:"page_size"`               // [Required] <p>the size of one page.&nbsp;Max=48<br /></p>
	QualityLevel *interface{} `json:"quality_level,omitempty"` // [Optional] <p>Item's latest content quality level. Applicable values:</p><p>1: TO_BE_IMPROVED<br />2: QUALIFIED<br />3: EXCELLENT</p>
}
type GetItemListByContentDiagnosisResponse struct {
	BaseResponse                                           // Common response fields
	Response     GetItemListByContentDiagnosisResponseData `json:"response"` // Response data
}
type GetItemListByContentDiagnosisResponseData struct {
	ItemList    []SuccessItem `json:"item_list"`     // [Required]
	TotalCount  int64         `json:"total_count"`   // [Required] <p>Total num of items match condition.<br /></p>
	HasNextPage bool          `json:"has_next_page"` // [Required] <p>This is to indicate whether the item list is more than one page. If this value is true, you may want to continue to check next page to retrieve the rest of items.<br /></p>
	NextOffset  string        `json:"next_offset"`   // [Required] <p>If has_next_page is true, this value need set to next request.offset<br /></p>
}
type GetItemListResponseDataItem struct {
	ItemId     int64      `json:"item_id"`     // [Required] Shopee's unique identifier for an item.
	ItemStatus ItemStatus `json:"item_status"` // [Required] <p>Enumerated type that defines the current status of the item. Applicable values: NORMAL,&nbsp;BANNED, UNLIST, <b><font color="#c24f4a">REVIEWING, SELLER_DELETE, SHOPEE_DELETE</font></b>.<br /></p>
	UpdateTime int64      `json:"update_time"` // [Required] The update time of item.
	Tag        *Tag       `json:"tag"`         // [Required]
}
type GetItemPromotionRequest struct {
	ItemIdList []int64 `json:"item_id_list" url:"item_id_list"` // [Required] Item ID list, can send 1 to 50 items.
}
type GetItemPromotionResponse struct {
	BaseResponse                              // Common response fields
	Response     GetItemPromotionResponseData `json:"response"`                // Response data
	DebugMessage string                       `json:"debug_message,omitempty"` //
}
type GetItemPromotionResponseData struct {
	SuccessList []GetItemPromotionResponseDataSuccess `json:"success_list"` // [Required] Success item promotion info.
	FailureList []ResponseDataFailure                 `json:"failure_list"` // [Required] Fail item promotion info.
}
type GetItemPromotionResponseDataSuccess struct {
	ItemId    int64              `json:"item_id"`   // [Required] The identity of product item.
	Promotion []SuccessPromotion `json:"promotion"` // [Required] Item promotion info list
}
type GetItemQualityRequest struct {
	ItemId uint64 `json:"item_id" url:"item_id"` // [Required] <p>Shopee item ID.</p>
}
type GetItemQualityResponse struct {
	BaseResponse                            // Common response fields
	Response     GetItemQualityResponseData `json:"response"` // Response data
}
type GetItemQualityResponseData struct {
	ItemQuality *ItemQuality `json:"item_quality"` // [Required] <p>Listing quality result.</p>
}
type GetItemTenureInfoRequest struct {
	ItemId *int64 `json:"item_id,omitempty"` // [Optional] <p>Need fill in item_id, if not fill in item_id or item_id = 0, will only return shop tenure info.</p>
}
type GetItemTenureInfoResponse struct {
	BaseResponse                               // Common response fields
	Response     GetItemTenureInfoResponseData `json:"response"` // Response data
}
type GetItemTenureInfoResponseData struct {
	TenureSetting []TenureSetting `json:"tenure_setting"` // [Required]
	Metadata      []Metadata      `json:"metadata"`       // [Required]
}
type GetItemViolationInfoRequest struct {
	ItemIdList []int64 `json:"item_id_list"` // [Required] <p>item_id list; limit [0,50]</p>
}
type GetItemViolationInfoResponse struct {
	BaseResponse                                  // Common response fields
	Response     GetItemViolationInfoResponseData `json:"response"` // Response data
}
type GetItemViolationInfoResponseData struct {
	ItemList []GetItemViolationInfoResponseDataItem `json:"item_list"` // [Required]
}
type GetItemViolationInfoResponseDataItem struct {
	ItemId            int64               `json:"item_id"`             // [Required] <p>Shopee's unique identifier for an item.<br /></p>
	ItemName          string              `json:"item_name"`           // [Required] <p>Name of the item.<br /></p>
	ItemStatus        ItemStatus          `json:"item_status"`         // [Required] <p>Enumerated type that defines the current status of the item. Applicable values: NORMAL, BANNED, UNLIST, SELLER_DELETE, SHOPEE_DELETE, REVIEWING.<br /></p>
	Deboost           bool                `json:"deboost"`             // [Required] <p>If deboost is true, means that the item's search ranking is lowered.<br /></p>
	ItemStatusDetails []ItemStatusDetails `json:"item_status_details"` // [Required]
	DeboostDetails    []DeboostDetails    `json:"deboost_details"`     // [Required]
	FailError         string              `json:"fail_error"`          // [Required] <p>Indicate error type if one element hit error.<br /></p>
	FailMessage       string              `json:"fail_message"`        // [Required] <p>Indicate error details if one element hit error.<br /></p>
}
type GetKitItemInfoRequest struct {
	ItemId int64 `json:"item_id" url:"item_id"` // [Required] <p>ID of kit item.</p>
}
type GetKitItemInfoResponse struct {
	BaseResponse                            // Common response fields
	Response     GetKitItemInfoResponseData `json:"response"` // Response data
}
type GetKitItemInfoResponseData struct {
	ProductInfo *ResponseDataProductInfo `json:"product_info"` // [Required]
}
type GetKitItemLimitRequest struct {
	CategoryId *int64 `json:"category_id,omitempty" url:"category_id,omitempty"` // [Optional] <p>Shopee's unique identifier for a category.<br /></p>
}
type GetKitItemLimitResponse struct {
	BaseResponse                             // Common response fields
	Response     GetKitItemLimitResponseData `json:"response"` // Response data
}
type GetKitItemLimitResponseData struct {
	PriceLimit                       *PriceLimit           `json:"price_limit"`                           // [Required]
	ItemNameLengthLimit              *StockLimit           `json:"item_name_length_limit"`                // [Required]
	ItemImageCountLimit              *StockLimit           `json:"item_image_count_limit"`                // [Required]
	DescriptionLimit                 *DescriptionLimit     `json:"description_limit"`                     // [Required]
	TierVariationNameLengthLimit     *StockLimit           `json:"tier_variation_name_length_limit"`      // [Required]
	TierVariationOptionLengthLimit   *StockLimit           `json:"tier_variation_option_length_limit"`    // [Required]
	WeightLimit                      *WeightLimit          `json:"weight_limit"`                          // [Required]
	DimensionLimit                   *DimensionLimit       `json:"dimension_limit"`                       // [Required]
	DtsLimit                         *ResponseDataDtsLimit `json:"dts_limit"`                             // [Required]
	ComponentCountLimitOfSingleModel *StockLimit           `json:"component_count_limit_of_single_model"` // [Required]
}
type GetMainItemListRequest struct {
	DirectItemId []int64 `json:"direct_item_id" url:"direct_item_id"` // [Required] <p>Item id of direct shop.</p>
}
type GetMainItemListResponse struct {
	BaseResponse                             // Common response fields
	Response     GetMainItemListResponseData `json:"response"` // Response data
}
type GetMainItemListResponseData struct {
	List []GetMainItemListResponseDataList `json:"list"` // [Required]
}
type GetMainItemListResponseDataList struct {
	DirectItemId int64 `json:"direct_item_id"` // [Required] <p>Item id of direct shop.</p>
	MainShopId   int64 `json:"main_shop_id"`   // [Required] <p>Id of main shop.</p>
	MainItemId   int64 `json:"main_item_id"`   // [Required] <p>Item id of main shop.</p>
}
type GetMartItemByOutletItemIdRequest struct {
	OutletItemId int64 `json:"outlet_item_id"` // [Required] <p>The item ID of the item in the outlet shop.</p>
}
type GetMartItemByOutletItemIdResponse struct {
	BaseResponse                                       // Common response fields
	Response     GetMartItemByOutletItemIdResponseData `json:"response"` // Response data
}
type GetMartItemByOutletItemIdResponseData struct {
	ItemMappingList []ItemMapping `json:"item_mapping_list"` // [Required] <p>A list of item mapping records between the Mart item and its corresponding outlet items.</p>
}
type GetMartItemMappingByIdRequest struct {
	MartItemId       int64   `json:"mart_item_id"`        // [Required] <p>The item ID of the item in the Mart shop.</p>
	OutletShopIdList []int64 `json:"outlet_shop_id_list"` // [Required] <p>A list of outlet shop IDs used to filter the mapping results.</p>
}
type GetMartItemMappingByIdResponse struct {
	BaseResponse                                    // Common response fields
	Response     GetMartItemMappingByIdResponseData `json:"response"` // Response data
}
type GetMartItemMappingByIdResponseData struct {
	ItemMappingList []ItemMapping `json:"item_mapping_list"` // [Required] <p>A list of item mapping records between the Mart item and its corresponding outlet items.</p>
}
type GetModelListRequest struct {
	ItemId int64 `json:"item_id" url:"item_id"` // [Required] The ID of the item
}
type GetModelListResponse struct {
	BaseResponse                          // Common response fields
	Response     GetModelListResponseData `json:"response"`                // Response data
	DebugMessage string                   `json:"debug_message,omitempty"` //
}
type GetModelListResponseData struct {
	TierVariation            []TierVariation                        `json:"tier_variation"`             // [Required] Variation config of item.
	Model                    []GetModelListResponseDataModel        `json:"model"`                      // [Required] Model list.
	StandardiseTierVariation []ResponseDataStandardiseTierVariation `json:"standardise_tier_variation"` // [Required] <p>Standardise Variation config of item.<br /></p>
}
type GetModelListResponseDataModel struct {
	PriceInfo             []ResponseDataModelPriceInfo `json:"price_info"`               // [Required] <p>Price info.</p><p>For&nbsp;<b><font color="#c24f4a">SG/MY/BR/MX/PL/ES/AR</font></b> seller:&nbsp;Sellers can set the price with two decimal place,&nbsp;other regions can only set the price as an integer.<br /></p>
	ModelId               int64                        `json:"model_id"`                 // [Required] Model ID.
	TierIndex             []int64                      `json:"tier_index"`               // [Required] Tier index of this model.
	PromotionId           uint64                       `json:"promotion_id"`             // [Required] Current promotion ID of this model.
	HasPromotion          bool                         `json:"has_promotion"`            // [Required] <p>Indicates whether the model is currently under any ongoing promotion.</p><p>  </p><p><br /></p>
	ModelSku              string                       `json:"model_sku"`                // [Required] SKU of this model. the length should be under 100.
	ModelStatus           string                       `json:"model_status"`             // [Required] <p>The model status. Should be&nbsp;MODEL_NORMAL or&nbsp;MODEL_UNAVAILABLE.&nbsp;MODEL_NORMAL models can be sold on the buyer's side, and MODEL_UNAVAILABLE models cannot be sold on the buyer's side.</p>
	PreOrder              *ItemPreOrder                `json:"pre_order"`                // [Required] (Only whitelisted users can use)
	StockInfoV2           *ModelStockInfoV2            `json:"stock_info_v2"`            // [Required] <p>new stock info.<br /></p><p>Please check this FAQ for more detail:&nbsp;<a href="https://open.shopee.com/faq?top=162&amp;sub=166&amp;page=1&amp;faq=230" target="_blank" style="font-size:14px;">https://open.shopee.com/faq?top=162&amp;sub=166&amp;page=1&amp;faq=230</a></p>
	GtinCode              string                       `json:"gtin_code"`                // [Required] <p><b><font color="#c24f4a">(Only TW seller and BR local seller available)</font></b> gtin code.</p>
	Weight                string                       `json:"weight"`                   // [Required] <p>The weight of this model, the unit is KG.</p><p>If don't set the weight of this model, will use the weight of item by default.</p>
	Dimension             *Dimension                   `json:"dimension"`                // [Required] <p>The dimension of this model.</p><p>If don't set the dimension of this model, will use the dimension of item by default.</p>
	IsFulfillmentByShopee bool                         `json:"is_fulfillment_by_shopee"` // [Required] <p>whether model is fulfillment by shopee</p>
	SspId                 int64                        `json:"ssp_id"`                   // [Required] <p>The ID of the Standardized Shop Product (SSP) to associate with the default model of the new item. The value must be greater than 0 when provided. If ssp_id is provided, cssp_id must also be provided.</p>
	CsspId                int64                        `json:"cssp_id"`                  // [Required] <p>The ID of the country-specific Standardized Shop Product (CSSP) to associate with the default model of the new item. The value must be greater than 0 when provided. This field is required when ssp_id is provided.</p>
	ModelName             string                       `json:"model_name"`               // [Required]
}
type GetProductCertificationRuleRequest struct {
	AttributeList []Attribute `json:"attribute_list,omitempty"` // [Optional] Item attributes.
	CategoryId    *int64      `json:"category_id,omitempty"`    // [Optional] ID of category.
}
type GetProductCertificationRuleResponse struct {
	BaseResponse                                         // Common response fields
	Response     GetProductCertificationRuleResponseData `json:"response"` // Response data
}
type GetProductCertificationRuleResponseData struct {
	CertificationRuleList []CertificationRule `json:"certification_rule_list"` // [Required] New description field. Only whitelist sellers can use it. If you use the field, please upload the description_type=extended otherwise api will return error. If you don't use this field, you don't need to upload the description_type or upload description_type=normal
}
type GetProductLockInfoRequest struct {
	IsDraft *bool   `json:"is_draft,omitempty" url:"is_draft,omitempty"` // [Optional] <p>Whether the item is an unpublished draft. If true, locks are calculated as item creation.</p>
	ItemId  uint64  `json:"item_id" url:"item_id"`                       // [Required] <p>Shopee item ID.</p>
	SspId   *uint64 `json:"ssp_id,omitempty" url:"ssp_id,omitempty"`     // [Optional] <p>SSP ID used to calculate SSP related locks. For published items: not passed means using the SSP bound to the item; 0 means unbinding SSP; greater than 0 means calculating with this SSP ID.</p>
}
type GetProductLockInfoResponse struct {
	BaseResponse                                // Common response fields
	Response     GetProductLockInfoResponseData `json:"response"` // Response data
}
type GetProductLockInfoResponseData struct {
	ImageEdit                *ImageEdit          `json:"image_edit"`                  // [Required] <p>Lock of editing item images.</p>
	NameEdit                 *ImageEdit          `json:"name_edit"`                   // [Required] <p>Lock of editing item name.</p>
	DescriptionEdit          *ImageEdit          `json:"description_edit"`            // [Required] <p>Lock of editing item description.</p>
	CategoryEdit             *ImageEdit          `json:"category_edit"`               // [Required] <p>Lock of editing category.</p>
	BrandEdit                *ImageEdit          `json:"brand_edit"`                  // [Required] <p>Lock of editing brand.</p>
	AttributeEdit            *AttributeEdit      `json:"attribute_edit"`              // [Required] <p>Lock of editing attributes.</p>
	TierVariationAdd         *ImageEdit          `json:"tier_variation_add"`          // [Required] <p>Lock of adding a variation.</p>
	TierVariationDelete      *ImageEdit          `json:"tier_variation_delete"`       // [Required] <p>Lock of deleting a variation.</p>
	TierVariationNameEdit    *ImageEdit          `json:"tier_variation_name_edit"`    // [Required] <p>Lock of editing variation name.</p>
	TierOptionAdd            *ImageEdit          `json:"tier_option_add"`             // [Required] <p>Lock of adding a variation option.</p>
	TierOptionDrag           *ImageEdit          `json:"tier_option_drag"`            // [Required] <p>Lock of reordering variation options.</p>
	TierOptionNameEdit       *ImageEdit          `json:"tier_option_name_edit"`       // [Required] <p>Lock of editing variation option name.</p>
	TierImageEdit            *ImageEdit          `json:"tier_image_edit"`             // [Required] <p>Lock of editing variation option images.</p>
	MinPurchaseLimitEdit     *ImageEdit          `json:"min_purchase_limit_edit"`     // [Required] <p>Lock of editing minimum purchase quantity.</p>
	ParentSkuEdit            *ImageEdit          `json:"parent_sku_edit"`             // [Required] <p>Lock of editing parent SKU.</p>
	ModelLevelDtsToggleEdit  *ImageEdit          `json:"model_level_dts_toggle_edit"` // [Required] <p>Lock of switching model level days to ship.</p>
	PreOrderEdit             *ImageEdit          `json:"pre_order_edit"`              // [Required] <p>Lock of editing pre-order.</p>
	DtsEdit                  *ImageEdit          `json:"dts_edit"`                    // [Required] <p>Lock of editing days to ship.</p>
	ConditionEdit            *ImageEdit          `json:"condition_edit"`              // [Required] <p>Lock of editing item condition.</p>
	WeightEdit               *ImageEdit          `json:"weight_edit"`                 // [Required] <p>Lock of editing weight.</p>
	DimensionEdit            *ImageEdit          `json:"dimension_edit"`              // [Required] <p>Lock of editing dimension.</p>
	LogisticChannelEdit      *ImageEdit          `json:"logistic_channel_edit"`       // [Required] <p>Lock of editing logistic channels.</p>
	CompatibilityEdit        *ImageEdit          `json:"compatibility_edit"`          // [Required] <p>Lock of editing vehicle compatibility.</p>
	VideoEdit                *ImageEdit          `json:"video_edit"`                  // [Required] <p>Lock of editing video.</p>
	SizeChartIdEdit          *ImageEdit          `json:"size_chart_id_edit"`          // [Required] <p>Lock of editing size chart.</p>
	MedicineIdEdit           *ImageEdit          `json:"medicine_id_edit"`            // [Required] <p>Lock of editing medicine ID.</p>
	ProductCertificationEdit *ImageEdit          `json:"product_certification_edit"`  // [Required] <p>Lock of editing product certification.</p>
	DangerousGoodsEdit       *DangerousGoodsEdit `json:"dangerous_goods_edit"`        // [Required] <p>Lock of editing dangerous goods.</p>
	ProductDelist            *ProductDelist      `json:"product_delist"`              // [Required] <p>Lock of delisting the item.</p>
	ProductPublish           *ImageEdit          `json:"product_publish"`             // [Required] <p>Lock of publishing the item.</p>
	ProductDelete            *ImageEdit          `json:"product_delete"`              // [Required] <p>Lock of deleting the item.</p>
	ModelLockInfo            *ModelLockInfo      `json:"model_lock_info"`             // [Required] <p>Model level locks. Map key is model_id, value contains the fields below.</p>
	ChannelLockInfo          *ImageEdit          `json:"channel_lock_info"`           // [Required] <p>Logistic channel level locks. Map key is logistic channel ID, value contains the fields below.</p>
}
type GetSspDetailRequest struct {
	CsspId *int64 `json:"cssp_id,omitempty" url:"cssp_id,omitempty"` // [Optional] <p>The ID of the country-specific Standardized Shop Product (CSSP).</p>
	SspId  *int64 `json:"ssp_id,omitempty" url:"ssp_id,omitempty"`   // [Optional] <p>The ID of the Standardized Shop Product (SSP).</p>
}
type GetSspDetailResponse struct {
	BaseResponse                          // Common response fields
	Response     GetSspDetailResponseData `json:"response"` // Response data
}
type GetSspDetailResponseData struct {
	SspInfo *SspInfo `json:"ssp_info,omitempty"` // [Optional] <p>The requested SSP details.</p>
}
type GetSspRecommendationResponse struct {
	BaseResponse                                  // Common response fields
	Response     GetSspRecommendationResponseData `json:"response"` // Response data
}
type GetSspRecommendationResponseData struct {
	AutoEnrollItems         []AutoEnrollItems `json:"auto_enroll_items,omitempty"`           // [Optional] <p>Items that are eligible for automatic SSP enrollment.</p>
	PossibleToBeEnrollItems []AutoEnrollItems `json:"possible_to_be_enroll_items,omitempty"` // [Optional] <p>Items that may be eligible for SSP enrollment.</p>
	AutoEnrollTime          *int64            `json:"auto_enroll_time,omitempty"`            // [Optional] <p>The automatic enrollment end time as a Unix timestamp in seconds. This field is meaningful for automatic-enrollment items and may be zero or absent otherwise.</p>
}
type GetVehicleListByCompatibilityDetailRequest struct {
	BrandId              *int64  `json:"brand_id,omitempty" url:"brand_id,omitempty"`       // [Optional] <p>ID of the brand.<br /></p>
	CompatibilityDetails string  `json:"compatibility_details" url:"compatibility_details"` // [Required] <p>To inform compatibility list, can be equal to Brand, Model, Year, or Version.<br /></p><p><br /></p><p>Pass the&nbsp;<b>compatibility_details="Brand"</b> to get all brand list;</p><p>Pass the <b>compatibility_details="Model" and brand_id=1234</b> to get all model list under brand_id=1234;<br /></p><p>Pass the&nbsp;<b>compatibility_details="Year" and brand_id=1234 and model_id=2345</b> to get all year list under brand_id=1234 and model_id=2345;</p><p>Pass the&nbsp;<b>compatibility_details="Version" and brand_id=1234 and model_id=2345 and year_id=3456</b> to get all version list under brand_id=1234 and model_id=2345 and year_id=3456.<br /></p>
	Language             *string `json:"language,omitempty" url:"language,omitempty"`       // [Optional] <p>If language is not uploaded, the default language=en, the following are the languages supported by different markets SG: en ; MY: en / ms-my / zh-hans ; TH: en / th ; VN: en / vi ; PH: en ; TW: en / zh-hant ; ID: en / id ; BR: en / pt-br ; MX: en / es-mx ; CO: en/es-CO ; CL: en/es-CL. Note: For markets that have already launched global tree, Crossboard shop only support returning en and zh-hans language data.<br /></p>
	ModelId              *int64  `json:"model_id,omitempty" url:"model_id,omitempty"`       // [Optional] <p>ID of the model.<br /></p>
	YearId               *int64  `json:"year_id,omitempty" url:"year_id,omitempty"`         // [Optional] <p>ID of the year.<br /></p>
}
type GetVehicleListByCompatibilityDetailResponse struct {
	BaseResponse                                                 // Common response fields
	Response     GetVehicleListByCompatibilityDetailResponseData `json:"response"` // Response data
}
type GetVehicleListByCompatibilityDetailResponseData struct {
	VehicleList []Vehicle `json:"vehicle_list"` // [Required]
}
type GetWeightRecommendationRequest struct {
	AttributeList   []Attribute      `json:"attribute_list"`             // [Required]
	BrandId         int64            `json:"brand_id"`                   // [Required] <p>Id of brand.<br /></p>
	CategoryId      int64            `json:"category_id"`                // [Required] <p>Shopee's unique identifier for a category.<br /></p>
	CoverImageId    string           `json:"cover_image_id"`             // [Required] <p>Image id of first product image.&nbsp;<br /></p>
	Description     *string          `json:"description,omitempty"`      // [Optional] <p>If description_type is normal , Description information should be set by this field.<br /></p>
	DescriptionInfo *DescriptionInfo `json:"description_info,omitempty"` // [Optional] <p>New description field. Only whitelist sellers can use it. If you use the field, please upload the description_type=extended.<br /></p>
	DescriptionType DescriptionType  `json:"description_type"`           // [Required] <p>Type of description, values: See Data Definition- description_type (normal , extended).<br /></p>
	ItemName        string           `json:"item_name"`                  // [Required] <p>Name of the item in local language.<br /></p>
}
type GetWeightRecommendationResponse struct {
	BaseResponse                                     // Common response fields
	Response     GetWeightRecommendationResponseData `json:"response"`                // Response data
	Data         *ResponseDataData                   `json:"data,omitempty"`          //
	DebugMessage string                              `json:"debug_message,omitempty"` //
}
type GetWeightRecommendationResponseData struct {
	NormalWeightRange []float64 `json:"normal_weight_range"` // [Required] <p>Recommended weight range, in kg. If there are no recommended results, return empty.<br /></p>
}
type GlobalItemDescriptionInfo struct {
	ExtendedDescription *DescriptionInfoExtendedDescription `json:"extended_description"` // [Required] <p>If description_type is extended , Description information will be returned through this field.<br /></p>
}
type GlobalItemVideo struct {
	VideoUrl     string `json:"video_url"`     // [Required] <p>Url of video.<br /></p>
	ThumbnailUrl string `json:"thumbnail_url"` // [Required] <p>Thumbnail of video.<br /></p>
	Duration     int64  `json:"duration"`      // [Required] <p>Duration of video.<br /></p>
}
type GroupItemInfo struct {
	GroupQtd           *string `json:"group_qtd,omitempty"`            // [Optional] <p>Example: The package contains 6 soda cans. Whether you are selling a pack of 6 cans (fardo) or a single can (unit), enter 6.<br /></p>
	GroupUnit          *string `json:"group_unit,omitempty"`           // [Optional] <p>Example: The package contains 6 soda cans. Whether you are selling a pack of 6 cans (fardo) or a single can (unit), enter UNI for the individual can.<br /></p>
	GroupUnitValue     *string `json:"group_unit_value,omitempty"`     // [Optional] <p>Example: The package contains 6 soda cans. Whether you are selling a pack of 6 cans (fardo) or a single can (unity), enter the value of the individual can.<br /></p>
	OriginalGroupPrice *string `json:"original_group_price,omitempty"` // [Optional] <p>Example: The item is a package that contains 6 soda cans. Enter the price of the whole package.<br /></p>
	GroupGtinSscc      *string `json:"group_gtin_sscc,omitempty"`      // [Optional] <p>Example: The item is a package that contains 6 soda cans. Please inform the GTIN SSCC code for the package.<br /></p>
	GroupGraiGtinSscc  *string `json:"group_grai_gtin_sscc,omitempty"` // [Optional] <p>Example: The item is box, that contain 6 packages. Each package contains 6 soda cans. Please inform the GRAI GTIN SSCC code for the Box.<br /></p>
}
type GtinLimit struct {
	GtinValidationRule string `json:"gtin_validation_rule"` // [Required] <p>Indicate gtin_code validation logic in&nbsp;</p><p>v2.product.add_item</p><p>v2.product.update_item<br />v2.product.init_tier_variation<br />v2.product.add_model<br />v2.product.update_model</p><p>- <b>Mandatory</b>: This field is required and must contain a correctly formatted GTiN number.</p><p>- <b>Flexible</b>: This field is required and must contain either a correctly formatted GTlN number or "00" todeclare that the item/model has no valid GTlN.<br />- <b>Optional</b>: This field is optional and can contain a correctly formatted GTiN number, "00" or be omittedentirely.&nbsp;&nbsp;</p>
}
type Image struct {
	ImageIdList []string `json:"image_id_list"` // [Required] <p>ID of image.<br /></p>
}
type ImageCategory struct {
	ImageId         string `json:"image_id"`         // [Required]
	SuggestCategory int64  `json:"suggest_category"` // [Required] <pre>IMAGE_CATEGORY_FEATURE = 1;<br />IMAGE_CATEGORY_WHITE_BACKGROUND = 2;<br />IMAGE_CATEGORY_KEY_SELLING_POINT = 3;<br />IMAGE_CATEGORY_TRY_ON = 4;<br />IMAGE_CATEGORY_OTHER = 5;</pre>
}
type ImageCount struct {
	MinImages         int64 `json:"min_images"`         // [Required] <p>Minimum images.</p>
	ExcludeLivestream bool  `json:"exclude_livestream"` // [Required] <p>Whether livestream items are excluded.</p>
}
type ImageEdit struct {
	IsLocked     bool          `json:"is_locked"`    // [Required] <p>Whether the field is locked and cannot be edited.</p>
	Tip          string        `json:"tip"`          // [Required] <p>Transify key of the lock reason. Empty string when not locked.</p>
	Placeholders *Placeholders `json:"placeholders"` // [Required] <p>Values for the placeholders in tip. Map key is the placeholder name.</p>
	IsSspLock    bool          `json:"is_ssp_lock"`  // [Required] <p>Whether the lock is caused by SSP.</p>
}
type ImageIssues struct {
	ImageId           string `json:"image_id"`            // [Required] <p>Image ID.</p>
	ImageQualityLevel int64  `json:"image_quality_level"` // [Required] <pre>IMAGE_QUALITY_LEVEL_NONE = 0;<br />IMAGE_QUALITY_LEVEL_PASS = 1;<br />IMAGE_QUALITY_LEVEL_NOT_PASS = 2;</pre>
}
type ImageNotUnfittedResult struct {
	ImageIssues []ImageIssues `json:"image_issues"` // [Required] <p>Image issue list.</p>
}
type Images struct {
	ImageIdList  []string `json:"image_id_list"`  // [Required] ID list of item image.
	ImageUrlList []string `json:"image_url_list"` // [Required] URL list of item image
	ImageRatio   string   `json:"image_ratio"`    // [Required]
}
type InitTierVariationResponseData struct {
	ItemId                   int64                                                   `json:"item_id"`                    // [Required] ID of item
	TierVariation            []TierVariation                                         `json:"tier_variation"`             // [Required] Variations of item
	Model                    []InitTierVariationResponseDataModel                    `json:"model"`                      // [Required]
	StandardiseTierVariation []InitTierVariationResponseDataStandardiseTierVariation `json:"standardise_tier_variation"` // [Required]
}
type InitTierVariationResponseDataModel struct {
	TierIndex   interface{}      `json:"tier_index"`   // [Required] Tier index of model. Index starts from 0.
	ModelId     int64            `json:"model_id"`     // [Required] ID of model
	ModelSku    string           `json:"model_sku"`    // [Required] Seller SKU of this model
	PriceInfo   []ModelPriceInfo `json:"price_info"`   // [Required]
	SellerStock []SellerStock    `json:"seller_stock"` // [Required] <p>new stock info<br /></p>
	Weight      float64          `json:"weight"`       // [Required] <p>The weight of this model, the unit is KG.</p><p>If don't set the weight of this model, will use the weight of item by default.</p><p>If set the dimension of this model, them must set the weight of this model.</p>
	Dimension   *Dimension       `json:"dimension"`    // [Required] <p>The dimension of this model.</p><p>If don't set the dimension of this model, will use the dimension of item by default.</p>
	SspId       int64            `json:"ssp_id"`       // [Required] <p>The ID of the Standardized Shop Product (SSP) to associate with the default model of the new item. The value must be greater than 0 when provided. If ssp_id is provided, cssp_id must also be provided.</p>
	CsspId      int64            `json:"cssp_id"`      // [Required] <p>The ID of the country-specific Standardized Shop Product (CSSP) to associate with the default model of the new item. The value must be greater than 0 when provided. This field is required when ssp_id is provided.</p>
	StockInfo   []ModelStockInfo `json:"stock_info"`   // [Required]
}
type InitTierVariationResponseDataStandardiseTierVariation struct {
	VariationId         interface{}                                           `json:"variation_id"`          // [Required]
	VariationName       string                                                `json:"variation_name"`        // [Required]
	VariationOptionList []ResponseDataStandardiseTierVariationVariationOption `json:"variation_option_list"` // [Required]
	VariationGroupId    interface{}                                           `json:"variation_group_id"`    // [Required]
}
type ItemAttribute struct {
	AttributeId           int64            `json:"attribute_id"`            // [Required] <p>The Identify of each attribute.<br /></p>
	OriginalAttributeName string           `json:"original_attribute_name"` // [Required] <p>The name of each attribute.<br /></p>
	AttributeValueList    []AttributeValue `json:"attribute_value_list"`    // [Required]
	IsMandatory           bool             `json:"is_mandatory"`            // [Required]
}
type ItemCertificationInfo struct {
	CertificationList []CertificationInfoCertification `json:"certification_list,omitempty"` // [Optional] <p>Array of certification records for the product, each containing type, certificate number, permit ID, and proof documents.</p><p>  </p><p><br /></p>
}
type ItemCertificationInfoCertification struct {
	PermitId            int64                                               `json:"permit_id"`            // [Required] <p>Permit ID, get from&nbsp;v2.product.get_product_certification_rule</p>
	CertificationNo     string                                              `json:"certification_no"`     // [Required] <p>Certification No.</p>
	ExpiryDate          int64                                               `json:"expiry_date"`          // [Required] <p>expiry timestamp</p>
	CertificationProofs []CertificationInfoCertificationCertificationProofs `json:"certification_proofs"` // [Required] <p>An array of proof documents for the certification; each element represents one proof file.</p>
}
type ItemComment struct {
	OrderSn       string        `json:"order_sn"`       // [Required] Shopee's unique identifier for an order.
	CommentId     interface{}   `json:"comment_id"`     // [Required] The identity of comment.
	Comment       string        `json:"comment"`        // [Required] The content of the comment.
	BuyerUsername string        `json:"buyer_username"` // [Required] The username of the buyer who posted the comment.
	ItemId        int64         `json:"item_id"`        // [Required] The commented item's id
	ModelId       int64         `json:"model_id"`       // [Required] <p>Shopee's unique identifier for a model of an item. It will only return 0 now.&nbsp;</p><p><b>Will be offline on <font color="#c24f4a">2024-12-27</font>, please switch to use model_id_list.</b></p>
	RatingStar    int64         `json:"rating_star"`    // [Required] Buyer's rating for the item.
	Editable      string        `json:"editable"`       // [Required] The editable status of the comment. The value may be one of  EXPIRED/EDITABLE/HAVE_EDIT_ONCE.
	Hidden        bool          `json:"hidden"`         // [Required] The comment is hidden or not.
	CreateTime    int64         `json:"create_time"`    // [Required] The create time of the comment.
	CommentReply  *CommentReply `json:"comment_reply"`  // [Required] The reply of the comment.
	ModelIdList   []int64       `json:"model_id_list"`  // [Required] <p>List of model id of the buyer's purchase corresponding to the comment.&nbsp;</p>
	Media         *Media        `json:"media"`          // [Required]
}
type ItemComplaintPolicy struct {
	AdditionalInformation       string       `json:"additional_information"`        // [Required]
	ComplaintAddressId          interface{}  `json:"complaint_address_id"`          // [Required]
	ExcludeEntrepreneurWarranty bool         `json:"exclude_entrepreneur_warranty"` // [Required]
	WarrantyTime                WarrantyTime `json:"warranty_time"`                 // [Required]
}
type ItemCountLimit struct {
	MaxLimit int64 `json:"max_limit"` // [Required] Item count max limit.
}
type ItemLogisticInfo struct {
	LogisticId           int64   `json:"logistic_id"`            // [Required] The identity of logistic channel.
	LogisticName         string  `json:"logistic_name"`          // [Required] The name of logistic.
	Enabled              bool    `json:"enabled"`                // [Required] Related to shopee.logistics.GetLogistics result.logistics.enabled only affect current item.
	ShippingFee          float64 `json:"shipping_fee"`           // [Required] Only needed when logistics fee_type = CUSTOM_PRICE.
	SizeId               int64   `json:"size_id"`                // [Required] If specify logistic fee_type is SIZE_SELECTION size_id is required.
	IsFree               bool    `json:"is_free"`                // [Required] when seller chooses this option, the shipping fee of this channel on item will be set to 0. Default value is False.
	EstimatedShippingFee float64 `json:"estimated_shipping_fee"` // [Required] Estimated shipping fee calculated by weight. Don't exist if channel is no-integrated.
	IncludePickup        bool    `json:"include_pickup"`         // [Required]
}
type ItemMapping struct {
	MartItemId   int64                     `json:"mart_item_id"`   // [Required] <p>The item ID of the item in the Mart shop.</p>
	OutletItemId int64                     `json:"outlet_item_id"` // [Required] <p>The item ID of the corresponding item in the outlet shop.</p>
	ModelMapping []ItemMappingModelMapping `json:"model_mapping"`  // [Required] <p>The mapping relationship between Mart models and outlet models under the mapped items.</p>
}
type ItemMappingModelMapping struct {
	MartModelId   int64 `json:"mart_model_id"`   // [Required] <p>The model ID of the product in the Mart shop.</p>
	OutletModelId int64 `json:"outlet_model_id"` // [Required] <p>The model ID of the corresponding product in the outlet shop.</p>
}
type ItemMetric struct {
	Metric       *ItemMetricMetric `json:"metric"`        // [Required] <p>Metric definition.</p>
	IsPass       bool              `json:"is_pass"`       // [Required] <p>Whether the metric passes.</p>
	ResultDetail *ResultDetail     `json:"result_detail"` // [Required] <p>Issue details. May be returned when the metric does not pass.</p>
}
type ItemMetricMetric struct {
	Field            int64             `json:"field"`             // [Required] <p>Item field checked by this metric.</p><pre>FIELD_TYPE_UNKNOWN = 0;<br />FIELD_TYPE_IMAGE = 1;<br />FIELD_TYPE_CATEGORY = 2;<br />FIELD_TYPE_TITLE = 3;<br />FIELD_TYPE_DESCRIPTION = 4;<br />FIELD_TYPE_WEIGHT = 5;<br />FIELD_TYPE_TIER_VARIATION = 6;<br />FIELD_TYPE_ATTRIBUTE = 7;<br />FIELD_TYPE_BRAND = 8;<br />FIELD_TYPE_SIZE_CHART = 9;<br />FIELD_TYPE_VIDEO = 10;</pre>
	MetricType       int64             `json:"metric_type"`       // [Required] <p>Metric type.</p><pre>METRIC_TYPE_UNKNOWN = 0;<br />METRIC_TYPE_IMAGE_NUM = 1;<br />METRIC_TYPE_WRONG_CATEGORY = 2;<br />METRIC_TYPE_QUALIFIED_ATTRIBUTE_NUM = 3;<br />METRIC_TYPE_IF_SIZE_CHART = 4;<br />METRIC_TYPE_IF_STANDARDIZED_VARIATION = 5;<br />METRIC_TYPE_IF_BRAND = 6;<br />METRIC_TYPE_DESC_LENGTH = 7;<br />METRIC_TYPE_TITLE_LENGTH = 8;<br />METRIC_TYPE_WRONG_WEIGHT = 9; // deprecated<br />METRIC_TYPE_IF_VIDEO = 10;<br />METRIC_TYPE_EXCELLENT_ATTRIBUTE_NUM = 11;<br />METRIC_TYPE_KIT_MIGRATION = 12;<br />METRIC_TYPE_LACK_KEY_ATTRIBUTE = 13;<br />METRIC_TYPE_TITLE_NOT_SPAM = 14;<br />METRIC_TYPE_TITLE_NOT_EXAGGERATE = 15;<br />METRIC_TYPE_TITLE_INCLUDE_ITEM_OR_BRAND_NAME = 16;<br />METRIC_TYPE_IMAGE_NOT_UNFITTED = 17;<br />METRIC_TYPE_IMAGE_NOT_BLURRY = 18;<br />METRIC_TYPE_IMAGE_CLEAN_BACKGROUND = 19;<br />METRIC_TYPE_ATTRIBUTE_MEANINGFUL = 20;<br />METRIC_TYPE_VARIATION_MEANINGFUL = 21;<br />METRIC_TYPE_IMAGE_COUNT = 22;<br />METRIC_TYPE_DESCRIPTION_CHAR_COUNT_OR_IMAGE_COUNT = 23;<br />METRIC_TYPE_TITLE_CHAR_COUNT = 24;<br />METRIC_TYPE_VIDEO_INCLUDE = 25;<br />METRIC_TYPE_IMAGE_NOT_WATERMARKED = 26;<br />New values may be added later, please handle unknown values.</pre>
	TaskDescription  *TaskDescription  `json:"task_description"`  // [Required] <p>Task description.</p>
	IssueDescription *TaskDescription  `json:"issue_description"` // [Required] <p>Issue description.</p>
	Tips             *TaskDescription  `json:"tips"`              // [Required] <p>Tips.</p>
	ClientCalculable bool              `json:"client_calculable"` // [Required] <p>Whether the metric can be calculated on client side with calculation_logic.</p>
	CalculationLogic *CalculationLogic `json:"calculation_logic"` // [Required] <p>Calculation parameters for client side evaluation. Returned when client_calculable is true. Each field is returned only when the corresponding metric exists.</p>
	Config           *Config           `json:"config"`            // [Required] <p>Metric config.</p>
}
type ItemModelPrice struct {
	ModelId   int64   `json:"model_id"`   // [Required] <p>Id of main model.</p>
	TierIndex []int64 `json:"tier_index"` // [Required] <p>Tier index of main model. Index starts from 0.</p>
	Price     float64 `json:"price"`      // [Required]
}
type ItemPreOrder struct {
	IsPreOrder bool   `json:"is_pre_order"`           // [Required] Pre-order
	DaysToShip *int64 `json:"days_to_ship,omitempty"` // [Optional] The days to ship. Only work for is_pre_order=true
}
type ItemPrice struct {
	ModelId       int64   `json:"model_id"`       // [Required] ID of model.
	OriginalPrice float64 `json:"original_price"` // [Required] Original price for model.
}
type ItemPriceInfo struct {
	Currency                     string  `json:"currency"`                         // [Required] The three-digit code representing the currency unit used for the item in Shopee Listings.
	OriginalPrice                float64 `json:"original_price"`                   // [Required] The original price of the item in the listing currency.
	CurrentPrice                 float64 `json:"current_price"`                    // [Required] The current price of the item in the listing currency. If product under a onging promotion, current_price will be the promotion price
	InflatedPriceOfOriginalPrice float64 `json:"inflated_price_of_original_price"` // [Required] The After-tax original price of the item in the listing currency.
	InflatedPriceOfCurrentPrice  float64 `json:"inflated_price_of_current_price"`  // [Required] The After-tax current price of the item in the listing currency.
	SipItemPrice                 float64 `json:"sip_item_price"`                   // [Required] The price of the item in sip.If item is for CNSC primary shop, this field will not be returned
	SipItemPriceSource           string  `json:"sip_item_price_source"`            // [Required]  source of sip' price. ( auto or manual).If item is for CNSC SIP primary shop, this field will not be returned
	LocalPrice                   float64 `json:"local_price"`                      // [Required] <p>The original price multiplied by the local adjustment rate equals the local price. The local price is denominated in the local currency and is rounded to two decimal places.</p>
	LocalPromotionPrice          float64 `json:"local_promotion_price"`            // [Required] <p>During the promotion period, the CB price is multiplied by the local adjustment rate. Once the promotion starts, the price remains unchanged. During the promotion, the local_promotion_price= current_price, which is denominated in the local currency and retained to two decimal places.<br /></p>
}
type ItemQuality struct {
	ItemId            uint64             `json:"item_id"`            // [Required] <p>Shopee item ID.</p>
	QualityLevel      int64              `json:"quality_level"`      // [Required] <p>Item quality level.</p><pre>QUALITY_LEVEL_NONE = 0; // not calculated yet<br />QUALITY_LEVEL_TO_BE_IMPROVED = 1;<br />QUALITY_LEVEL_QUALIFIED = 2;<br />QUALITY_LEVEL_EXCELLENT = 3;</pre>
	QualityVersionId  uint64             `json:"quality_version_id"` // [Required] <p>Quality rule version.</p>
	ItemMetricList    []ItemMetric       `json:"item_metric_list"`   // [Required] <p>Result of each quality metric.</p>
	VisibilityControl *VisibilityControl `json:"visibility_control"` // [Required] <p>Visibility control.</p>
}
type ItemSetting struct {
	ItemName          string                     `json:"item_name"`                  // [Required] <p>The name of this kit item.<br /></p>
	Images            *Image                     `json:"images"`                     // [Required] <p>Item images with 1:1 ratio.<br /></p>
	LongImages        *Image                     `json:"long_images,omitempty"`      // [Optional] <p>Item images with 3:4 ratio.<br /></p>
	VideoUploadId     []string                   `json:"video_upload_id,omitempty"`  // [Optional] <p>Video upload ID returned from video uploading API. Only accept one video_upload_id.<br /></p>
	Description       *string                    `json:"description,omitempty"`      // [Optional] <p>If description_type is normal, description information should be set by this field.<br /></p>
	DescriptionInfo   *DescriptionInfo           `json:"description_info,omitempty"` // [Optional] <p>Rich text description field. Only whitelist sellers can use it. If you use the field, please upload the description_type=extended otherwise api will return error. If you don't use this field, you don't need to upload the description_type or upload description_type=normal<br /></p>
	DescriptionType   DescriptionType            `json:"description_type"`           // [Required] <p>See Data Definition- description_type (normal , extended). If you want to use extended_description, this field must be inputed.<br /></p>
	LogisticInfo      []Logistic                 `json:"logistic_info"`              // [Required] <p>Logistic channel setting.<br /></p>
	Unlisted          *bool                      `json:"unlisted,omitempty"`         // [Optional] <p>Unlist or not.<br /></p>
	ItemSku           *string                    `json:"item_sku,omitempty"`         // [Optional] <p>SKU tag of item<br /></p>
	Weight            float64                    `json:"weight"`                     // [Required] <p>The weight of this kit item, the unit is KG.<br /></p>
	Dimension         *Dimension                 `json:"dimension,omitempty"`        // [Optional] <p>The dimension of this kit item.<br /></p>
	PreOrder          *ItemPreOrder              `json:"pre_order,omitempty"`        // [Optional] <p>Pre order setting.<br /></p>
	ModelList         []ItemSettingModel         `json:"model_list"`                 // [Required] <p>Model info list, model number at most 9.<br /></p>
	TierVariationList []ItemSettingTierVariation `json:"tier_variation_list"`        // [Required] <p>Tier variation info list.&nbsp;</p><p>Only support one tier variation, and each kit item can have from 1 to 9 kit variations.</p>
}
type ItemSettingModel struct {
	TierIndex     []int64     `json:"tier_index"`          // [Required] <p>Tier index of this kit model.</p>
	ModelSku      *string     `json:"model_sku,omitempty"` // [Optional] <p>Seller SKU of this kit model, model_sku length information needs to be no more than 100 characters.<br /></p>
	OriginalPrice float64     `json:"original_price"`      // [Required] <p>Original price of this kit model.</p>
	ComponentList []Component `json:"component_list"`      // [Required] <p>Please get the amount of item/model that one kit model support from get_kit_item_limit.</p>
}
type ItemSettingTierVariation struct {
	Name       *string                          `json:"name,omitempty"` // [Optional] <p>Tier variation name.<br /></p>
	OptionList []ItemSettingTierVariationOption `json:"option_list"`    // [Required] <p>Tier variation option info list.<br /></p>
}
type ItemSettingTierVariationOption struct {
	Option string     `json:"option"`          // [Required] <p>Option name.<br /></p>
	Image  *ImageInfo `json:"image,omitempty"` // [Optional] <p>Option image.<br /></p>
}
type ItemStatusDetails struct {
	ViolationType   string `json:"violation_type"`    // [Required] <p>Violation types defined by Shopee.&nbsp;Applicable values:&nbsp;</p><p>Prohibited Listing</p><p>Counterfeit and IP Infringement</p><p>Spam</p><p>Inappropriate Image</p><p>Insufficient Information</p><p>Mall Listing Improvement</p><p>Other Listing Improvement<br /></p>
	ViolationReason string `json:"violation_reason"`  // [Required] <p>The reason for violation.<br /></p>
	Suggestion      string `json:"suggestion"`        // [Required] <p>Shopee provides you with suggestions for modifying items.<br /></p>
	FixDeadlineTime int64  `json:"fix_deadline_time"` // [Required] <p>Action required deadline. Empty if no deadline.<br /></p>
	UpdateTime      int64  `json:"update_time"`       // [Required] <p>Latest update time.<br /></p>
}
type ItemStock struct {
	ModelId     *int64        `json:"model_id,omitempty"` // [Optional] 0 for no model item.
	SellerStock []SellerStock `json:"seller_stock"`       // [Required] <p>new stock info（Please notice that stock(including Seller Stock and Shopee Stock) should be larger than or equal to real-time reserved stock）<br /></p>
}
type ItemTaxInfo struct {
	Cest              string        `json:"cest"`                // [Required]
	Csosn             string        `json:"csosn"`               // [Required]
	DiffStateCfop     string        `json:"diff_state_cfop"`     // [Required]
	MeasureUnit       string        `json:"measure_unit"`        // [Required]
	Ncm               string        `json:"ncm"`                 // [Required]
	Origin            string        `json:"origin"`              // [Required]
	SameStateCfop     string        `json:"same_state_cfop"`     // [Required]
	AdditionalInfo    string        `json:"additional_info"`     // [Required]
	ExTipi            string        `json:"ex_tipi"`             // [Required]
	FciNum            string        `json:"fci_num"`             // [Required]
	FederalStateTaxes string        `json:"federal_state_taxes"` // [Required]
	OperationType     OperationType `json:"operation_type"`      // [Required]
	PisCofinsCst      string        `json:"pis_cofins_cst"`      // [Required]
	RecopiNum         string        `json:"recopi_num"`          // [Required]
	TaxRuleId         interface{}   `json:"tax_rule_id"`         // [Required]
}
type Licenses struct {
	FileName *string `json:"file_name,omitempty"` // [Optional] <p>Brand registration certificate image name, len &lt;&nbsp;254<br /></p>
	FileHash *string `json:"file_hash,omitempty"` // [Optional] <p>Image id of brand registration certificate image , max input num of file = 1 , each file's length&lt;=498<br /></p>
}
type LinkItemToSspRequest struct {
	ItemId         int64       `json:"item_id"`          // [Required] <p>The ID of the item.</p>
	ModelCsspPairs []ModelCssp `json:"model_cssp_pairs"` // [Required] <p>Non-empty mappings between item models and CSSPs. Each mapping requires model_id and cssp_id; ssp_id is optional.</p>
}
type LinkItemToSspResponse struct {
	BaseResponse // Common response fields
}
type ListAttributeTree struct {
	AttributeId        int64                         `json:"attribute_id"`         // [Required] <p>Attribute ID</p>
	Mandatory          bool                          `json:"mandatory"`            // [Required] <p>Is mandatory or not</p>
	Name               string                        `json:"name"`                 // [Required] <p>Attribute Name</p>
	AttributeValueList []AttributeTreeAttributeValue `json:"attribute_value_list"` // [Required] <p>All available values for this attribute<br /></p>
	AttributeInfo      *AttributeTreeAttributeInfo   `json:"attribute_info"`       // [Required] <p>Attribute extra info</p>
	MultiLang          []MultiLang                   `json:"multi_lang"`           // [Required] <p>Attribute translate info</p>
}
type Logistic struct {
	LogisticId  int64    `json:"logistic_id"`            // [Required] <p>ID of the channel.<br /></p>
	Enabled     bool     `json:"enabled"`                // [Required] <p>Whether channel is enabled for this kit item.<br /></p>
	ShippingFee *float64 `json:"shipping_fee,omitempty"` // [Optional] <p>Shipping fee. Only needed when logistics fee_type = CUSTOM_PRICE.<br /></p>
	SizeId      *int64   `json:"size_id,omitempty"`      // [Optional] <p>Size ID. Only needed when logistic fee_type = SIZE_SELECTION.<br /></p>
	IsFree      *bool    `json:"is_free,omitempty"`      // [Optional] <p>Whether cover shipping fee for buyer.<br /></p>
}
type LogisticInfo struct {
	SizeId               int64       `json:"size_id"`                // [Required] Size ID
	ShippingFee          float64     `json:"shipping_fee"`           // [Required] Shipping fee
	Enabled              bool        `json:"enabled"`                // [Required] Whether this channel is enabled for this item
	LogisticId           int64       `json:"logistic_id"`            // [Required] Logistic channel ID
	IsFree               bool        `json:"is_free"`                // [Required] Whether cover shipping fee for buyer
	EstimatedShippingFee interface{} `json:"estimated_shipping_fee"` // [Required]
	IncludePickup        bool        `json:"include_pickup"`         // [Required]
	LogisticName         string      `json:"logistic_name"`          // [Required]
}
type MaxPurchaseLimit struct {
	PurchaseLimit *int64 `json:"purchase_limit,omitempty"` // [Optional] <p>maximum purchase limit for each order.</p>
}
type Measurement struct {
	InputType   string `json:"input_type"`   // [Required] <p>there are 3 kinds of measurement type: Single Dropdown, Input Single Number, Input Range Number.<br /></p>
	DisplayName string `json:"display_name"` // [Required] <p>name of column header (measurement)<br /></p>
	Unit        string `json:"unit"`         // [Required] <p>the unit of this size measurement.<br /></p>
}
type MeasurementValue struct {
	Value    float64 `json:"value"`     // [Required] <p>if the input_type of measurement is single input number, measurement will have one value which is returned by this field.<br /></p>
	MinValue float64 `json:"min_value"` // [Required] <p>if the input_type of measurement is input range number, measurement will be a range which is returned by 2 fields: min_value and max_value.<br /></p>
	MaxValue float64 `json:"max_value"` // [Required] <p>if the input_type of measurement is input range number, measurement will be a range which is returned by 2 fields: min_value and max_value.<br /></p>
	Option   string  `json:"option"`    // [Required] <p>if the input_type of measurement is single dropdown, measurement will have one value which is returned by this field.<br /></p>
}
type Media struct {
	ImageUrlList []string `json:"image_url_list"` // [Required] <p>List of image url uploaded by the buyer in the comment.</p>
	VideoUrlList []string `json:"video_url_list"` // [Required] <p>List of video url uploaded by the buyer in the comment.</p>
}
type Metadata struct {
	AllowItemManagment  bool    `json:"allow_item_managment"`  // [Required] <p>Indicate whether item can change tenrue (shop-level setting).</p>
	SsplPossibleTenures []int64 `json:"sspl_possible_tenures"` // [Required] <p>Indicate which tenure item can set (shop-level setting).</p>
	CanChangeTenures    bool    `json:"can_change_tenures"`    // [Required]
}
type ModelComponent struct {
	ComponentItemId           int64  `json:"component_item_id"`             // [Required] <p>ID of the item that composes this kit model.<br /></p>
	ComponentItemName         string `json:"component_item_name"`           // [Required] <p>Name of the item that composes this kit model.<br /></p>
	ComponentModelId          int64  `json:"component_model_id"`            // [Required] <p>ID of the model that composes this kit model.<br /></p>
	ComponentModelName        string `json:"component_model_name"`          // [Required] <p>Name of the model that composes this kit model.<br /></p>
	Quantity                  int64  `json:"quantity"`                      // [Required] <p>The amount of the item/model that composes this kit model.<br /></p>
	MainComponent             bool   `json:"main_component"`                // [Required] <p>Whether this item/model is the main component for this kit.</p>
	ComponentItemOrModelImage string `json:"component_item_or_model_image"` // [Required]
	ComponentItemOrModelSku   string `json:"component_item_or_model_sku"`   // [Required]
}
type ModelCssp struct {
	ModelId int64  `json:"model_id"`         // [Required] <p>The ID of the item model.</p>
	CsspId  int64  `json:"cssp_id"`          // [Required] <p>The ID of the country-specific Standardized Shop Product (CSSP).</p>
	SspId   *int64 `json:"ssp_id,omitempty"` // [Optional] <p>The optional ID of the parent Standardized Shop Product (SSP).</p>
}
type ModelLockInfo struct {
	PriceEdit           *ImageEdit `json:"price_edit"`            // [Required] <p>Lock of editing price.</p>
	SipItemPriceEdit    *ImageEdit `json:"sip_item_price_edit"`   // [Required] <p>Lock of editing SIP item price.</p>
	SellerStockEdit     *ImageEdit `json:"seller_stock_edit"`     // [Required] <p>Lock of editing seller stock.</p>
	SellerStockReduce   *ImageEdit `json:"seller_stock_reduce"`   // [Required] <p>Lock of reducing seller stock.</p>
	AvailableStatusEdit *ImageEdit `json:"available_status_edit"` // [Required] <p>Lock of editing model available status.</p>
	SkuEdit             *ImageEdit `json:"sku_edit"`              // [Required] <p>Lock of editing model SKU.</p>
	SkuImageEdit        *ImageEdit `json:"sku_image_edit"`        // [Required] <p>Lock of editing model image.</p>
	GtinEdit            *ImageEdit `json:"gtin_edit"`             // [Required] <p>Lock of editing GTIN.</p>
	ModelDelete         *ImageEdit `json:"model_delete"`          // [Required] <p>Lock of deleting the model.</p>
	DtsEdit             *ImageEdit `json:"dts_edit"`              // [Required] <p>Lock of editing model days to ship.</p>
	PreOrderEdit        *ImageEdit `json:"pre_order_edit"`        // [Required] <p>Lock of editing model pre-order.</p>
	WeightEdit          *ImageEdit `json:"weight_edit"`           // [Required] <p>Lock of editing model weight.</p>
	DimensionEdit       *ImageEdit `json:"dimension_edit"`        // [Required] <p>Lock of editing model dimension.</p>
}
type ModelMapping struct {
	PmodelId int64 `json:"pmodel_id"` // [Required] <p>ID of model for the P Item.</p>
	AmodelId int64 `json:"amodel_id"` // [Required] <p>ID of model for the A Item.<br /></p>
}
type ModelPreOrder struct {
	IsPreOrder interface{} `json:"is_pre_order"`           // [Required] <p>Indicate whether the model is pre-order.</p>
	DaysToShip *int64      `json:"days_to_ship,omitempty"` // [Optional] <p>The days to ship for pre-order model.</p>
}
type ModelPriceInfo struct {
	OriginalPrice float64 `json:"original_price"` // [Required] Original price
}
type ModelStockInfo struct {
	NormalStock interface{} `json:"normal_stock"` // [Required]
	StockType   interface{} `json:"stock_type"`   // [Required]
}
type ModelStockInfoV2 struct {
	SummaryInfo  *StockInfoV2SummaryInfo              `json:"summary_info"`  // [Required] <p>stock summary Info<br /></p>
	SellerStock  []ResponseDataStockInfoV2SellerStock `json:"seller_stock"`  // [Required] <p>Seller-managed stock<br /></p>
	ShopeeStock  []ResponseDataStockInfoV2SellerStock `json:"shopee_stock"`  // [Required] <p>Shopee warehouse stock<br /></p>
	AdvanceStock *StockInfoV2AdvanceStock             `json:"advance_stock"` // [Required] <p>Only for PH/VN/ID/MY local selected shops.</p>
}
type MultiLang struct {
	Language string `json:"language"` // [Required] <p>Language</p>
	Value    string `json:"value"`    // [Required] <p>Translate result</p>
}
type Placeholders struct {
	Type  string `json:"type"`  // [Required] <p>fixed_text: value is plain text; transify_key: value is a Transify key.</p>
	Value string `json:"value"` // [Required] <p>Placeholder value.</p>
}
type PriceLimit struct {
	MinLimit float64 `json:"min_limit"` // [Required] Item price max limit.
	MaxLimit float64 `json:"max_limit"` // [Required] Item price min limit.
}
type ProductCategoryRecommendRequest struct {
	ItemName          string  `json:"item_name" url:"item_name"`                                         // [Required] name of item
	ProductCoverImage *string `json:"product_cover_image,omitempty" url:"product_cover_image,omitempty"` // [Optional] <p>Please use the image id returned by v2.media_space.upload_image api, we will ignore if this field is empty string<br /></p>
}
type ProductCategoryRecommendResponse struct {
	BaseResponse                                      // Common response fields
	Response     ProductCategoryRecommendResponseData `json:"response"` // Response data
}
type ProductCategoryRecommendResponseData struct {
	CategoryId []int64 `json:"category_id"` // [Required] Shopee's unique identifier for a category.
}
type ProductDelist struct {
	IsLocked           bool          `json:"is_locked"`            // [Required] <p>Whether the field is locked and cannot be edited.</p>
	Tip                string        `json:"tip"`                  // [Required] <p>Transify key of the lock reason. Empty string when not locked.</p>
	Placeholders       *Placeholders `json:"placeholders"`         // [Required] <p>Values for the placeholders in tip. Map key is the placeholder name.</p>
	IsSspLock          bool          `json:"is_ssp_lock"`          // [Required] <p>Whether the lock is caused by SSP.</p>
	CacheStockQuantity uint64        `json:"cache_stock_quantity"` // [Required] <p>Cached stock quantity.</p>
}
type ProductGetAttributeTreeRequest struct {
	CategoryIdList []int64 `json:"category_id_list" url:"category_id_list"`     // [Required] <p>max count is 20</p>
	Language       *string `json:"language,omitempty" url:"language,omitempty"` // [Optional] <p>Language<br />Support Lanuage:<br />"SG": [        "en",        "zh-Hans",        "ms"      ],&nbsp;</p><p>"MY": [        "en",        "zh-Hans",        "ms"      ], <br />"PH": [        "en",        "zh-Hans"      ], <br />"VN": [        "vn",        "en"      ], <br />"ID": [        "id",        "en"      ], <br />"TH": [        "th",        "en"      ], <br />"BR": [        "pt-BR",        "en"      ], <br />"MX": [        "es-MX",        "en"      ], <br />"CO": [        "es-CO",        "en"      ], <br />"CL": [        "es-CL",        "en"      ], <br />"TW": [        "zh-Hant",        "zh-Hans",        "en"      ],<br />"IN": [        "en",        "hi"      ]<br /></p>
}
type ProductGetAttributeTreeResponse struct {
	BaseResponse                                     // Common response fields
	Response     ProductGetAttributeTreeResponseData `json:"response"`                // Response data
	DebugMessage string                              `json:"debug_message,omitempty"` //
}
type ProductGetAttributeTreeResponseData struct {
	List []ProductGetAttributeTreeResponseDataList `json:"list"` // [Required] <p>Each result corresponds to one category in category_ids<br /></p>
}
type ProductGetAttributeTreeResponseDataList struct {
	AttributeTree []ListAttributeTree `json:"attribute_tree"` // [Required] <p>One category's attribute trees</p>
	CategoryId    int64               `json:"category_id"`    // [Required] <p>Category ID</p>
	Warning       string              `json:"warning"`        // [Required] <p>Warning msg</p>
}
type ProductGetBrandListRequest struct {
	CategoryId int64   `json:"category_id" url:"category_id"`               // [Required] ID of category.
	Language   *string `json:"language,omitempty" url:"language,omitempty"` // [Optional] <p>If language is not uploaded, the default language=en, the following are the languages supported by different markets SG: en ; MY: en / ms-my / zh-hans ; TH: en / th ; VN: en / vi ; PH: en ; TW: en / zh-hant ; ID: en / id ;  BR: en / pt-br ;  MX: en / es-mx ; CO: en/es-CO ; CL: en/es-CL. Note: For markets that have already launched global tree, Crossboard shop only support returning en and zh-hans language data</p>
	Offset     int64   `json:"offset" url:"offset"`                         // [Required] Specifies the starting entry of data to return in the current call. Default is 0. If data is more than one page,this field needs to be replaced with "next_offset" to request,and the offset can be some entry to start next call.
	PageSize   int64   `json:"page_size" url:"page_size"`                   // [Required] the size of one page.Max=100
	Status     int64   `json:"status" url:"status"`                         // [Required] Brand status , 1: normal brand, 2: pending brand
}
type ProductGetBrandListResponse struct {
	BaseResponse                                 // Common response fields
	Response     ProductGetBrandListResponseData `json:"response"`                // Response data
	DebugMessage string                          `json:"debug_message,omitempty"` //
}
type ProductGetBrandListResponseData struct {
	BrandList   []ResponseDataBrand `json:"brand_list"`    // [Required]
	HasNextPage bool                `json:"has_next_page"` // [Required]  This is to indicate whether the item list is more than one page. If this value is true, you may want to continue to check next page to retrieve the rest of items.
	NextOffset  int64               `json:"next_offset"`   // [Required] If has_next_page is true, this value need set to next request.offset
	IsMandatory bool                `json:"is_mandatory"`  // [Required] Whether is mandatory.
	InputType   string              `json:"input_type"`    // [Required] <p>Input type: DROP_DOWN</p>
}
type ProductGetCategoryRequest struct {
	Language *string `json:"language,omitempty" url:"language,omitempty"` // [Optional] <p>If language is not uploaded, the default language=en, the following are the languages supported by different markets SG: en ; MY: en / ms-my / zh-hans ; TH: en / th ; VN: en / vi ; PH: en ; TW: en / zh-hant ; ID: en / id ;  BR: en / pt-br ;  MX: en / es-mx ; CO: en/es-CO ; CL: en/es-CL .Note: For markets that have already launched global tree, Crossboard shop only support returning en and zh-hans language data</p>
}
type ProductGetCategoryResponse struct {
	BaseResponse                                // Common response fields
	Response     ProductGetCategoryResponseData `json:"response"` // Response data
}
type ProductGetCategoryResponseData struct {
	CategoryList []Category `json:"category_list"` // [Required]
}
type ProductGetItemListRequest struct {
	ItemStatus     []ItemStatus `json:"item_status" url:"item_status"`                               // [Required] <p>NORMAL/BANNED/UNLIST/<b><font color="#c24f4a">REVIEWING/SELLER_DELETE/SHOPEE_DELETE</font></b></p><p>If you want to search multiple status, please upload the url like this: item_status=NORMAL&amp;item_status=BANNED</p>
	Offset         int64        `json:"offset" url:"offset"`                                         // [Required] Specifies the starting entry of data to return in the current call. Default is 0. if data is more than one page, the offset can be some entry to start next call.
	PageSize       int64        `json:"page_size" url:"page_size"`                                   // [Required] the size of one page.Max=100
	UpdateTimeFrom *int64       `json:"update_time_from,omitempty" url:"update_time_from,omitempty"` // [Optional]  The update_time_from and update_time_to fields specify a date range for retrieving orders (based on the item update time). The update_time_from field is the starting date range.
	UpdateTimeTo   *int64       `json:"update_time_to,omitempty" url:"update_time_to,omitempty"`     // [Optional] The update_time_from and update_time_to fields specify a date range for retrieving orders (based on the item update time). The update_time_to field is the ending date range
}
type ProductGetItemListResponse struct {
	BaseResponse                                // Common response fields
	Response     ProductGetItemListResponseData `json:"response"` // Response data
}
type ProductGetItemListResponseData struct {
	Item        []GetItemListResponseDataItem `json:"item"`          // [Required] list of item info with item_id/ item_status/ update_time
	TotalCount  int64                         `json:"total_count"`   // [Required] total count of all items
	HasNextPage bool                          `json:"has_next_page"` // [Required] This is to indicate whether the item list is more than one page. If this value is true, you may want to continue to check next page to retrieve the rest of items.
	NextOffset  int64                         `json:"next_offset"`   // [Required] if has_next_page is true, this value need set to next request.offset
	Next        string                        `json:"next"`          // [Required]
}
type ProductGetRecommendAttributeRequest struct {
	CategoryId   int64   `json:"category_id" url:"category_id"`                           // [Required] ID of category
	CoverImageId *string `json:"cover_image_id,omitempty" url:"cover_image_id,omitempty"` // [Optional] Cover image id of item
	ItemName     string  `json:"item_name" url:"item_name"`                               // [Required] name of item
}
type ProductGetRecommendAttributeResponse struct {
	BaseResponse                                          // Common response fields
	Response     ProductGetRecommendAttributeResponseData `json:"response"` // Response data
}
type ProductGetRecommendAttributeResponseData struct {
	AttributeList []ResponseDataAttribute `json:"attribute_list"` // [Required] Attribute info list.
}
type ProductGetSizeChartDetailRequest struct {
	SizeChartId int64 `json:"size_chart_id" url:"size_chart_id"` // [Required] <p>ID of new size chart<br /></p>
}
type ProductGetSizeChartDetailResponse struct {
	BaseResponse                                       // Common response fields
	Response     ProductGetSizeChartDetailResponseData `json:"response"` // Response data
}
type ProductGetSizeChartDetailResponseData struct {
	SizeChartId    int64           `json:"size_chart_id"`    // [Required] <p>ID of new size chart<br /></p>
	SizeChartName  string          `json:"size_chart_name"`  // [Required] <p>name of new size chart<br /></p>
	SizeChartTable *SizeChartTable `json:"size_chart_table"` // [Required] <p>new size chart is a table format which include multiple columns. each column has column header (measurement) and multiple values (measurement value) of this column.<br /></p>
}
type ProductGetSizeChartListRequest struct {
	CategoryId string  `json:"category_id" url:"category_id"`           // [Required] <p>category id under this shop<br /></p>
	Cursor     *string `json:"cursor,omitempty" url:"cursor,omitempty"` // [Optional] <p>Specifies the starting entry of data to return in the current call. Default is "". If data is more than one page, the cursor can be some entry to start next call.<br /></p>
	PageSize   string  `json:"page_size" url:"page_size"`               // [Required] <p>the size of one page.&nbsp;Max=50.<br /></p>
}
type ProductGetSizeChartListResponse struct {
	BaseResponse                                     // Common response fields
	Response     ProductGetSizeChartListResponseData `json:"response"` // Response data
}
type ProductGetSizeChartListResponseData struct {
	SizeChartList []ResponseDataSizeChart `json:"size_chart_list"` // [Required]
	TotalCount    interface{}             `json:"total_count"`     // [Required] <p>total number of new size chart under requested category_id<br /></p>
	NextCursor    string                  `json:"next_cursor"`     // [Required] <p>if next_cursor has value, this value need set to next request.cursor<br /></p>
}
type ProductGetVariationsRequest struct {
	CategoryId int64 `json:"category_id" url:"category_id"` // [Required] <p>Leaf category id</p>
}
type ProductGetVariationsResponse struct {
	BaseResponse       // Common response fields
	Data         *Data `json:"data,omitempty"` // <p>standardized tier variation data<br /></p>
}
type ProductInfo struct {
	ItemId               *uint64                     `json:"item_id,omitempty"`                 // [Optional] <p>Shopee item ID. Pass 0 or omit when the item is being created.</p>
	Name                 *string                     `json:"name,omitempty"`                    // [Optional] <p>Item name.</p>
	Status               *int64                      `json:"status,omitempty"`                  // [Optional] <p>Item status.</p>
	CategoryPath         []uint64                    `json:"category_path,omitempty"`           // [Optional] <p>Category path from the first level category to the leaf category.</p>
	BrandId              *uint64                     `json:"brand_id,omitempty"`                // [Optional] <p>Brand ID.</p>
	DescriptionInfo      *ProductInfoDescriptionInfo `json:"description_info,omitempty"`        // [Optional] <p>Item description.</p>
	Attributes           []Attributes                `json:"attributes,omitempty"`              // [Optional] <p>Attributes.</p>
	Images               []string                    `json:"images,omitempty"`                  // [Optional] <p>Item image ID list.</p>
	LongImages           []string                    `json:"long_images,omitempty"`             // [Optional] <p>Long image ID list.</p>
	GalleryImages        []string                    `json:"gallery_images,omitempty"`          // [Optional] <p>Gallery image ID list.</p>
	VideoList            []ProductInfoVideo          `json:"video_list,omitempty"`              // [Optional] <p>Videos.</p>
	SizeChartInfo        *ProductInfoSizeChartInfo   `json:"size_chart_info,omitempty"`         // [Optional] <p>Size chart.</p>
	TierVariation        []ProductInfoTierVariation  `json:"tier_variation,omitempty"`          // [Optional] <p>Custom variations.</p>
	StdTierVariationList []StdTierVariation          `json:"std_tier_variation_list,omitempty"` // [Optional] <p>Standardized variations.</p>
}
type ProductInfoDescriptionInfo struct {
	Description     *string          `json:"description,omitempty"`      // [Optional] <p>Description content. Format depends on description_type.</p>
	DescriptionType *DescriptionType `json:"description_type,omitempty"` // [Optional] <p>normal: plain text description; json: rich text description, the description is a JSON string like {"field_list":[{"type":0,"value":"text"},{"type":1,"value":"image_id"}]}, type 0 is text and 1 is image.</p>
}
type ProductInfoLogisticInfo struct {
	Enabled              bool        `json:"enabled"`                // [Required]
	EstimatedShippingFee interface{} `json:"estimated_shipping_fee"` // [Required]
	IncludePickup        bool        `json:"include_pickup"`         // [Required]
	IsFree               bool        `json:"is_free"`                // [Required]
	LogisticId           interface{} `json:"logistic_id"`            // [Required]
	LogisticName         string      `json:"logistic_name"`          // [Required]
	SizeId               interface{} `json:"size_id"`                // [Required]
}
type ProductInfoModel struct {
	ModelId       int64            `json:"model_id"`       // [Required] <p>ID of this kit model.<br /></p>
	ModelSku      string           `json:"model_sku"`      // [Required] <p>Seller SKU of this kit model.<br /></p>
	OriginalPrice float64          `json:"original_price"` // [Required] <p>Original price of this kit model.<br /></p>
	TierIndex     []int64          `json:"tier_index"`     // [Required] <p>Tier index of this kit model.<br /></p>
	ComponentList []ModelComponent `json:"component_list"` // [Required]
}
type ProductInfoSizeChartInfo struct {
	SizeChart   *string `json:"size_chart,omitempty"`    // [Optional] <p>Size chart image ID.</p>
	SizeChartId *uint64 `json:"size_chart_id,omitempty"` // [Optional] <p>Size chart template ID.</p>
}
type ProductInfoTierVariation struct {
	Name    *string  `json:"name,omitempty"`    // [Optional] <p>The tier variation name.</p>
	Options []string `json:"options,omitempty"` // [Optional] <p>The available tier variation options.</p>
	Images  []string `json:"images,omitempty"`  // [Optional] <p>Image identifiers associated with the SSP or CSSP.</p>
}
type ProductInfoVideo struct {
	VideoId  *string `json:"video_id,omitempty"`  // [Optional] <p>Video ID.</p>
	Vid      *string `json:"vid,omitempty"`       // [Optional] <p>Video vid.</p>
	ThumbUrl *string `json:"thumb_url,omitempty"` // [Optional] <p>Video cover.</p>
	Duration *int64  `json:"duration,omitempty"`  // [Optional] <p>Duration in seconds.</p>
	Version  *int64  `json:"version,omitempty"`   // [Optional] <p>Video version.</p>
}
type ProductInitTierVariationRequest struct {
	ItemId                   int64                      `json:"item_id"`                              // [Required] ID of item
	Model                    []AddModelRequestModel     `json:"model"`                                // [Required] Model info list, model number at most 50
	StandardiseTierVariation []StandardiseTierVariation `json:"standardise_tier_variation,omitempty"` // [Optional] <p>There is at least one standardise_tier_variation and&nbsp;tier_variation.</p><p><br /></p><p>If you want to update one tier/two tier to no tier, can just pass the tier_variation and standardise_tier_variation as [], and pass the model &gt;&gt; tier_index as [], meanwhile pass the original_price, seller_stock, etc., to set the price and stock for the modified product with no tier structure.<br /></p>
}
type ProductInitTierVariationResponse struct {
	BaseResponse                               // Common response fields
	Response     InitTierVariationResponseData `json:"response"`                // Response data
	DebugMessage string                        `json:"debug_message,omitempty"` //
}
type ProductUpdatePriceRequest struct {
	ItemId    *int64      `json:"item_id,omitempty"`    // [Optional] ID of item.
	PriceList []ItemPrice `json:"price_list,omitempty"` // [Optional] Length should be between 1 to 50.
}
type ProductUpdatePriceResponse struct {
	BaseResponse                         // Common response fields
	Response     UpdatePriceResponseData `json:"response"`                // Response data
	DebugMessage string                  `json:"debug_message,omitempty"` //
}
type ProductUpdateStockRequest struct {
	ItemId    int64       `json:"item_id"`    // [Required] ID of item.
	StockList []ItemStock `json:"stock_list"` // [Required] Length should be between 1 to 50.
}
type ProductUpdateStockResponse struct {
	BaseResponse                                // Common response fields
	Response     ProductUpdateStockResponseData `json:"response"`                // Response data
	DebugMessage string                         `json:"debug_message,omitempty"` //
}
type ProductUpdateStockResponseData struct {
	FailureList []UpdatePriceResponseDataFailure        `json:"failure_list"` // [Required] Fail model list.
	SuccessList []ProductUpdateStockResponseDataSuccess `json:"success_list"` // [Required] Success model list.
}
type ProductUpdateStockResponseDataSuccess struct {
	ModelId    int64  `json:"model_id"`    // [Required] ID of model.
	LocationId string `json:"location_id"` // [Required] <p>location id; This field and the stock field are returned in pairs<br /></p>
	Stock      int64  `json:"stock"`       // [Required] <p>stock;This field is returned if seller stock is used in the request, and normal stock fields are not returned.<br /></p>
}
type ProductUpdateTierVariationRequest struct {
	ItemId                   int64                             `json:"item_id"`                              // [Required] ID of item.
	ModelList                []UpdateTierVariationRequestModel `json:"model_list,omitempty"`                 // [Optional] <p>Item's model list</p>
	StandardiseTierVariation []StandardiseTierVariation        `json:"standardise_tier_variation,omitempty"` // [Optional] <p>&nbsp;item standardise tier variation<br />&nbsp;There is at least one standardise_tier_variation and&nbsp;tier_variation&nbsp;<br /></p>
}
type ProductUpdateTierVariationResponse struct {
	BaseResponse        // Common response fields
	DebugMessage string `json:"debug_message,omitempty"` //
}
type PromotionPriceInfo struct {
	PromotionPrice float64 `json:"promotion_price"` // [Required] Promotion price.
}
type PromotionStockInfoV2 struct {
	SummaryInfo        interface{} `json:"summary_info"`         // [Required] <p>stock summary info<br /></p>
	TotalReservedStock int64       `json:"total_reserved_stock"` // [Required] <p>Total Stock reserved for promotion<br /></p>
}
type PublishItem struct {
	OutletItemId      *int64                    `json:"outlet_item_id,omitempty"`      // [Optional] <p>The item ID of the item in the Outlet shop.</p>
	Model             []PublishItemModel        `json:"model,omitempty"`               // [Optional] <p>The outlet model list.</p>
	LogisticInfo      []PublishItemLogisticInfo `json:"logistic_info,omitempty"`       // [Optional] <p>The logistic information of the outlet item.</p>
	PurchaseLimitInfo *PurchaseLimitInfo        `json:"purchase_limit_info,omitempty"` // [Optional] <p>The purchase limit information of the outlet item.</p>
}
type PublishItemLogisticInfo struct {
	LogisticId  *int64       `json:"logistic_id,omitempty"`  // [Optional] <p>The logistics channel ID used for shipping the item.</p>
	Enabled     interface{}  `json:"enabled"`                // [Required] <p>Indicates whether the logistics channel is enabled for the item.</p>
	ShippingFee *float64     `json:"shipping_fee,omitempty"` // [Optional] <p>The shipping fee charged to the buyer for this logistics channel.</p>
	SizeId      *int64       `json:"size_id,omitempty"`      // [Optional] <p>The parcel size ID used to calculate shipping fees.</p>
	IsFree      *interface{} `json:"is_free,omitempty"`      // [Optional] <p>Indicates whether free shipping is applied for this logistics channel.</p>
}
type PublishItemModel struct {
	RelateMartModelId *int64         `json:"relate_mart_model_id,omitempty"` // [Optional] <p>The related model ID of the product in the Mart shop.</p>
	ModelStatus       *string        `json:"model_status,omitempty"`         // [Optional] <p>The model status.</p>
	OriginalPrice     *float64       `json:"original_price,omitempty"`       // [Optional] <p>The original price of the outlet model.</p>
	SellerStock       []SellerStock  `json:"seller_stock,omitempty"`         // [Optional] <p>The seller stock by location.</p>
	PreOrder          *ModelPreOrder `json:"pre_order,omitempty"`            // [Optional] <p>The pre-order setting of the model.</p>
}
type PublishItemToOutletShopResponse struct {
	BaseResponse // Common response fields
}
type PurchaseLimitInfo struct {
	MinPurchaseLimit *int64            `json:"min_purchase_limit,omitempty"` // [Optional] <p>minimum purchase count for each order</p>
	MaxPurchaseLimit *MaxPurchaseLimit `json:"max_purchase_limit,omitempty"` // [Optional] <p><br /></p>
}
type RegisterBrandRequest struct {
	AdditionalInformation    *string    `json:"additional_information,omitempty"`     // [Optional] Additional notes or comment can seller can add, length<=254.
	AppLogoImageId           *string    `json:"app_logo_image_id,omitempty"`          // [Optional] Image_id  of logo for  app client,please input hashcode of this picture.
	BrandDescription         *string    `json:"brand_description,omitempty"`          // [Optional] The description of this brand, can input the information, length<=254.
	BrandRegion              *string    `json:"brand_region,omitempty"`               // [Optional] <p>origin region of brand.</p>
	BrandRegistrationWebsite *string    `json:"brand_registration_website,omitempty"` // [Optional] <p>The link to brand registration website, It is mandatory when brand name hit blacklist.len&lt;254<br /></p>
	BrandWebsite             *string    `json:"brand_website,omitempty"`              // [Optional] Official website of brand, length<=254.
	CategoryList             []int64    `json:"category_list"`                        // [Required] Category_id list for this brand, please input category in L1 or L2. Max input num of category_id is 50.
	Licenses                 []Licenses `json:"licenses,omitempty"`                   // [Optional] <p>For appeal blacklisted brand data</p>
	OriginalBrandName        string     `json:"original_brand_name"`                  // [Required] Brand name, length<=254.
	PcLogoImageId            *string    `json:"pc_logo_image_id,omitempty"`           // [Optional] Image_id  of logo for  pc client,please input hashcode of this picture.
	ProductImage             *Image     `json:"product_image"`                        // [Required]
}
type RegisterBrandResponse struct {
	BaseResponse                           // Common response fields
	Response     RegisterBrandResponseData `json:"response"` // Response data
}
type RegisterBrandResponseData struct {
	BrandId           int64  `json:"brand_id"`            // [Required] The identity of brand.
	OriginalBrandName string `json:"original_brand_name"` // [Required] Brand name
}
type ReplyCommentRequest struct {
	CommentList []Comment `json:"comment_list"` // [Required] The list of comment. The limit is between 1 and 100.
}
type ReplyCommentResponse struct {
	BaseResponse                          // Common response fields
	Response     ReplyCommentResponseData `json:"response"` // Response data
}
type ReplyCommentResponseData struct {
	ResultList []ReplyCommentResponseDataResult `json:"result_list"` // [Required] The result list of the request comment list.
}
type ReplyCommentResponseDataResult struct {
	CommentId   int64  `json:"comment_id"`   // [Required] The identity of comment.
	FailError   string `json:"fail_error"`   // [Required] Indicate error details if one element hit error.
	FailMessage string `json:"fail_message"` // [Required] Indicate error type if one element hit error.
}
type RequestCertificationInfo struct {
	CertificationList []RequestCertificationInfoCertification `json:"certification_list,omitempty"` // [Optional] <p>Array of certification records for the product, each containing type, certificate number, permit ID, and proof documents.</p><p>  </p><p><br /></p>
}
type RequestCertificationInfoCertification struct {
	CertificationNo     string               `json:"certification_no"`               // [Required] <p>Certification number issued by the regulatory or certifying authority; uniquely identifies the certification.</p><p>refer to<br /><a href="https://seller.shopee.ph/edu/article/24236" target="_blank">https://seller.shopee.ph/edu/article/24236</a></p>
	PermitId            int64                `json:"permit_id"`                      // [Required] <p>Platform-defined permit ID used to link to a specific certification template or rule.</p><p>get from&nbsp;v2.product.get_product_certification_rule</p>
	ExpiryDate          *int64               `json:"expiry_date,omitempty"`          // [Optional] <p>Expiry timestamp. Required for PH, but not needed for TW.</p>
	CertificationProofs *CertificationProofs `json:"certification_proofs,omitempty"` // [Optional] <p>An array of proof documents for the certification; each element represents one proof file.&lt;path&gt;&lt;/path&gt;</p>
}
type RequestComponent struct {
	ComponentItemId  int64  `json:"component_item_id"`            // [Required] <p>ID of the item that composes this kit model.</p>
	ComponentModelId *int64 `json:"component_model_id,omitempty"` // [Optional] <p>ID of the model that composes this kit model.</p>
}
type RequestImage struct {
	ImageIdList []string `json:"image_id_list"`         // [Required] Image ID.
	ImageRatio  *string  `json:"image_ratio,omitempty"` // [Optional] <p>Ratio of image, <br />OptionalAllowed ratios :<br />"1:1" (default)&nbsp;<br />"3:4"<br /></p>
}
type RequestItemSetting struct {
	ItemName          *string                    `json:"item_name,omitempty"`           // [Optional] <p>The name of this kit item.<br /></p>
	Images            *Image                     `json:"images,omitempty"`              // [Optional] <p>Item images with 1:1 ratio.<br /></p>
	LongImages        *Image                     `json:"long_images,omitempty"`         // [Optional] <p>Item images with 3:4 ratio.<br /></p>
	VideoUploadId     []string                   `json:"video_upload_id,omitempty"`     // [Optional] <p>Video upload ID returned from video uploading API. Only accept one video_upload_id.<br /></p>
	Description       *string                    `json:"description,omitempty"`         // [Optional] <p>If description_type is normal, description information should be set by this field.<br /></p>
	DescriptionInfo   *DescriptionInfo           `json:"description_info,omitempty"`    // [Optional] <p>Rich text description field. Only whitelist sellers can use it. If you use the field, please upload the description_type=extended otherwise api will return error. If you don't use this field, you don't need to upload the description_type or upload description_type=normal<br /></p>
	DescriptionType   *DescriptionType           `json:"description_type,omitempty"`    // [Optional] <p>See Data Definition- description_type (normal , extended). If you want to use extended_description, this field must be inputed.<br /></p>
	LogisticInfo      []Logistic                 `json:"logistic_info,omitempty"`       // [Optional] <p>Logistic channel setting.<br /></p>
	Unlisted          *bool                      `json:"unlisted,omitempty"`            // [Optional] <p>Unlist or not.<br /></p>
	ItemSku           *string                    `json:"item_sku,omitempty"`            // [Optional] <p>SKU tag of item<br /></p>
	Weight            *float64                   `json:"weight,omitempty"`              // [Optional] <p>The weight of this kit item, the unit is KG.<br /></p>
	Dimension         *Dimension                 `json:"dimension,omitempty"`           // [Optional] <p>The dimension of this kit item.<br /></p>
	PreOrder          *ItemPreOrder              `json:"pre_order,omitempty"`           // [Optional] <p>Pre order setting.<br /></p>
	ModelList         []RequestItemSettingModel  `json:"model_list,omitempty"`          // [Optional] <p>Model info list, model number at most 9.<br /></p>
	TierVariationList []ItemSettingTierVariation `json:"tier_variation_list,omitempty"` // [Optional] <p>Tier variation info list.&nbsp;</p><p>Only support one tier variation, and each kit item can have from 1 to 9 kit variations.</p>
}
type RequestItemSettingModel struct {
	ModelId       *int64      `json:"model_id,omitempty"`       // [Optional] <p>ID of this kit model.<br /></p>
	TierIndex     []int64     `json:"tier_index"`               // [Required] <p>Tier index of this kit model.<br /></p>
	ModelSku      *string     `json:"model_sku,omitempty"`      // [Optional] <p>Seller SKU of this kit model, model_sku length information needs to be no more than 100 characters.<br /></p>
	OriginalPrice *float64    `json:"original_price,omitempty"` // [Optional] <p>Original price of this kit model.<br /></p>
	ComponentList []Component `json:"component_list,omitempty"` // [Optional] <p>Please get the amount of item/model that one kit model support from get_kit_item_limit.<br /></p>
}
type RequestTaxInfo struct {
	Ncm               *string        `json:"ncm,omitempty"`                 // [Optional] <p>Mercosur Common Nomenclature, it is a convention between Mercosur member countries to easily recognize goods, services and productive factors negotiated among themselves.&nbsp;(BR region)<br /></p><p><br />NCM must have 8 digits, OR, if your item doesn't have a NCM enter the value "00"</p>
	SameStateCfop     *string        `json:"same_state_cfop,omitempty"`     // [Optional] Tax Code of Operations and Installments for orders that seller and buyer are in the same state. It identifies a specific operation by category at the time of issuing the invoice.
	DiffStateCfop     *string        `json:"diff_state_cfop,omitempty"`     // [Optional] Tax Code of Operations and Installments for orders that seller and buyer are in different states. It identifies a specific operation by category at the time of issuing the invoice.
	Csosn             *string        `json:"csosn,omitempty"`               // [Optional] Code of Operation Status – Simples Nacional, code for company operations to identify the origin of the goods and the taxation regime of the operations.
	Origin            *string        `json:"origin,omitempty"`              // [Optional] Product source, domestic or foreig
	Cest              *string        `json:"cest,omitempty"`                // [Optional] <p>Tax Replacement Specifying Code (CEST), to separate within the same NCM products that do or do not have ICMS tax substitution. (BR region)<br /><br />CEST must have 7 digits, OR, if your item doesn't have a CEST enter the value "00".<br /></p>
	MeasureUnit       *string        `json:"measure_unit,omitempty"`        // [Optional] <p>(BR region)<br /><br /></p><p>The value must be provided in uppercase and must match one of the supported units below:<br /><br /></p><p>AMPOLA, BALDE, BANDEJ, BARRA, BISNAG, BLOCO, BOBINA, BOMB, CAPS, CART, CENTO, CJ, CM, CM2, CX, CX2, CX3, CX5, CX10, CX15, CX20, CX25, CX50, CX100, DISP, DUZIA, EMBAL, FARDO, FOLHA, FRASCO, GALAO, GF, GRAMAS, JOGO, KG, KIT, LATA, LITRO, M, M2, M3, MILHEI, ML, MWH, PACOTE, PALETE, PARES, PC, POTE, K, RESMA, ROLO, SACO, SACOLA, TAMBOR, TANQUE, TON, TUBO, UN, VASIL, VIDRO.</p>
	InvoiceOption     *InvoiceOption `json:"invoice_option,omitempty"`      // [Optional] Value shuold be one of NO_INVOICES VAT_MARGIN_SCHEME_INVOICES VAT_INVOICES NON_VAT_INVOICES and if value is NON_VAT_INVOICE vat_rate should be null (PL region)
	VatRate           *string        `json:"vat_rate,omitempty"`            // [Optional] <p>Value should be one of 0% 5% 8% 23% NO_VAT_RATE (PL region)</p><p><strong>AR local shops:</strong> To change the VAT rate, submit an allowed rate for the shop as a percentage string, for example <code>21%</code> or <code>10.5%</code>. Omit this field to leave the current AR VAT rate unchanged.</p><p>AR request fragment: <code>{&quot;tax_info&quot;:{&quot;vat_rate&quot;:&quot;21%&quot;}}</code></p>
	HsCode            *string        `json:"hs_code,omitempty"`             // [Optional] HS Code. (Only for IN region)
	TaxCode           *string        `json:"tax_code,omitempty"`            // [Optional] Tax Code. (Only for IN region)
	TaxType           *TaxType       `json:"tax_type,omitempty"`            // [Optional] <p>tax_type only for TW whitelist shop. Shopee will referred Tax type when substitute sellers for issuing e-receipts to buyers. All variations share the same tax type. The meaning of value:&nbsp;</p><p>0: no tax type</p><p>1: tax-able</p><p>2: tax-free</p>
	Pis               *string        `json:"pis,omitempty"`                 // [Optional] <p>Only for BR shop.</p><p>PIS - Programa de Integração Social (Social Integration Program). It is a government tax to collect resources for the payment of unemployment insurance and other employee related rights.</p><p>PIS % - the tax applied to this product</p>
	Cofins            *string        `json:"cofins,omitempty"`              // [Optional] <p>Only for BR shop.<br /></p><p>COFINS – Contribuição para Financiamento da Seguridade Social (Contribution for Social Security Funding). It&nbsp;is a government tax to collect resources for public health system and social security.</p><p>COFINS&nbsp;% - the tax applied to this product</p>
	IcmsCst           *string        `json:"icms_cst,omitempty"`            // [Optional] <p>Only for BR shop.<br /></p><p>ICMS - Imposto sobre Circulação de Mercadorias e Serviços (Circulation of Goods and Services Tax).&nbsp;</p><p>CST - Código da Situação Tributária (Tax Situation Code) is represented by a combination of 3 numbers with the purpose of demonstrating the origin of a product and determining the form of taxation that will apply to it. Therefore, each digit in the CST Table has a specific meaning: the first digit indicates the origin of the operation, the second digit represents the ICMS taxation on the operation and the third digit provides additional information about the form of taxation.</p>
	PisCofinsCst      *string        `json:"pis_cofins_cst,omitempty"`      // [Optional] <p>Only for BR shop.</p><p>The CST PIS/Cofins is a code on the Electronic Invoice (NF-e) that identifies the tax situation of PIS (Programa de Integração Social) and Cofins (Contribuição para o Financiamento da Seguridade Social) in sales of goods.</p>
	FederalStateTaxes *string        `json:"federal_state_taxes,omitempty"` // [Optional] <p>Only for BR shop.</p><p>Enter the total percentage of the combination of federal, state, and municipal taxes, using up to two decimals.</p>
	OperationType     *OperationType `json:"operation_type,omitempty"`      // [Optional] <p>Only for BR shop.</p><p>1: Retailer</p><p>2: Manufacturer</p>
	ExTipi            *string        `json:"ex_tipi,omitempty"`             // [Optional] <p>Only for BR shop.<br /></p><p>The EXTIPI field in the NF-e (Nota Fiscal Eletrônica) is used to indicate if there's an exception to the IPI (Imposto sobre Produtos Industrializados) tax rate for a specific product.</p>
	FciNum            *string        `json:"fci_num,omitempty"`             // [Optional] <p>Only for BR shop.<br /></p><p>The FCI Control Number is a unique identifier assigned to each import FCI (Import Content Form). It's mandatory on the corresponding NF-e (electronic invoice) to ensure compliance with Brazilian import tax regulations.</p>
	RecopiNum         *string        `json:"recopi_num,omitempty"`          // [Optional] <p>Only for BR shop.</p><p>RECOPI NACIONAL is a Brazilian government system that facilitates the registration and management of tax-exempt operations involving paper destined for printing books, newspapers, and periodicals (known as "papel imune" in Portuguese).</p>
	AdditionalInfo    *string        `json:"additional_info,omitempty"`     // [Optional] <p>Only for BR shop.</p><p>Include relevant information to display on Invoice.</p>
	GroupItemInfo     *GroupItemInfo `json:"group_item_info,omitempty"`     // [Optional] <p>Only for BR shop.</p><p>Required if the item is a group item.</p>
	ExportCfop        *string        `json:"export_cfop,omitempty"`         // [Optional] <p><br />7101 - for sales of self-produced goods</p><p>7102 - resale of third-party goods</p>
}
type ResponseDataAttribute struct {
	AttributeId        int64                     `json:"attribute_id"`         // [Required] ID of attribute.
	AttributeValueList []AttributeAttributeValue `json:"attribute_value_list"` // [Required] Value list of this attribute.
}
type ResponseDataAttributeAttributeValue struct {
	ValueId           interface{} `json:"value_id"`            // [Required]
	ValueUnit         string      `json:"value_unit"`          // [Required]
	OriginalValueName string      `json:"original_value_name"` // [Required]
}
type ResponseDataBrand struct {
	OriginalBrandName string `json:"original_brand_name"` // [Required] Original name of brand
	BrandId           int64  `json:"brand_id"`            // [Required]
	DisplayBrandName  string `json:"display_brand_name"`  // [Required] Display name of brand
}
type ResponseDataComplaintPolicy struct {
	WarrantyTime                WarrantyTime `json:"warranty_time"`                 // [Required] Value should be in one of ONE_YEAR TWO_YEARS OVER_TWO_YEARS.
	ExcludeEntrepreneurWarranty bool         `json:"exclude_entrepreneur_warranty"` // [Required] If True means "I exclude warranty complaints for entrepreneur"
	AdditionalInformation       string       `json:"additional_information"`        // [Required] Additional information for complaint policy
}
type ResponseDataData struct {
	NormalWeightRange interface{} `json:"normal_weight_range"` // [Required]
}
type ResponseDataDtsLimit struct {
	NonPreOrderDaysToShip int64       `json:"non_pre_order_days_to_ship"` // [Required] <p>Days to ship for non pre-order products.<br /></p>
	SupportPreOrder       bool        `json:"support_pre_order"`          // [Required] <p>Whether support pre_order for the category.<br /></p>
	DaysToShipLimit       *StockLimit `json:"days_to_ship_limit"`         // [Required] <p>Days to ship for pre-order products.<br /></p>
}
type ResponseDataFailure struct {
	ItemId       int64  `json:"item_id"`       // [Required] Failed item id
	FailedReason string `json:"failed_reason"` // [Required] Failed reason
}
type ResponseDataItemCertificationInfo struct {
	CertificationList []ItemCertificationInfoCertification `json:"certification_list"` // [Required] <p>Array of certification records for the product, each containing type, certificate number, permit ID, and proof documents.</p>
}
type ResponseDataLogisticInfo struct {
	EstimatedShippingFee float64 `json:"estimated_shipping_fee"` // [Required] Estimated shipping fee.
	LogisticName         string  `json:"logistic_name"`          // [Required] Name of logistics channel.
	Enabled              bool    `json:"enabled"`                // [Required] Whether this channel is enabled.
	LogisticId           int64   `json:"logistic_id"`            // [Required] ID of this channel.
	IsFree               bool    `json:"is_free"`                // [Required] Whether cover shipping fee for buyer.
}
type ResponseDataModel struct {
	TierIndex   []int64          `json:"tier_index"`   // [Required] model tier index
	ModelId     int64            `json:"model_id"`     // [Required] ID of model
	ModelSku    string           `json:"model_sku"`    // [Required] Seller SKU of this model, model_sku length information needs to be no more than 100 characters.
	PriceInfo   []ModelPriceInfo `json:"price_info"`   // [Required]
	SellerStock []SellerStock    `json:"seller_stock"` // [Required] <p>new stock info</p>
	Weight      float64          `json:"weight"`       // [Required] <p>The weight of this model, the unit is KG.</p><p>If don't set the weight of this model, will use the weight of item by default.</p><p>If set the dimension of this model, them must set the weight of this model.</p>
	Dimension   *Dimension       `json:"dimension"`    // [Required] <p>The dimension of this model.</p><p>If don't set the dimension of this model, will use the dimension of item by default.</p>
	StockInfo   []ModelStockInfo `json:"stock_info"`   // [Required]
}
type ResponseDataModelPriceInfo struct {
	Currency                     string  `json:"currency"`                         // [Required] <p>Currency for the item price.</p>
	CurrentPrice                 float64 `json:"current_price"`                    // [Required] Current price of item.
	OriginalPrice                float64 `json:"original_price"`                   // [Required] Original price of item.
	InflatedPriceOfOriginalPrice float64 `json:"inflated_price_of_original_price"` // [Required] Original price of item after tax.
	InflatedPriceOfCurrentPrice  float64 `json:"inflated_price_of_current_price"`  // [Required] Current price of item after tax.
	SipItemPrice                 float64 `json:"sip_item_price"`                   // [Required] <p>SIP item price. If item is from SIP primary shop, this field will be returned.</p>
	SipItemPriceSource           string  `json:"sip_item_price_source"`            // [Required] <p>SIP item price source, could be manual or auto.If item is from SIP primary shop, this field will be returned.</p>
	SipItemPriceCurrency         string  `json:"sip_item_price_currency"`          // [Required] <p>The currency of sip_item_price.If item is from SIP primary shop, this field will be returned.<br /></p>
	LocalPrice                   float64 `json:"local_price"`                      // [Required] <p>The original price multiplied by the local adjustment rate equals the local price. The local price is denominated in the local currency and is rounded to two decimal places.</p><p>&lt;path&gt;&lt;/path&gt;<br /></p>
	LocalPromotionPrice          float64 `json:"local_promotion_price"`            // [Required] <p>During the promotion period, the CB price is multiplied by the local adjustment rate. Once the promotion starts, the price remains unchanged. During the promotion, the local_promotion_price= current_price, which is denominated in the local currency and retained to two decimal places.<br /></p><p>&lt;path&gt;&lt;/path&gt;<br /></p>
}
type ResponseDataPageInfo struct {
	Cursor  int64 `json:"cursor"`   // [Required]
	HasNext bool  `json:"has_next"` // [Required]
}
type ResponseDataPriceInfo struct {
	CurrentPrice  float64 `json:"current_price"`  // [Required] Current price of item
	OriginalPrice float64 `json:"original_price"` // [Required] Original price of item
}
type ResponseDataProductInfo struct {
	ItemId            int64                      `json:"item_id"`             // [Required] <p>ID of this kit item.<br /></p>
	ItemName          string                     `json:"item_name"`           // [Required] <p>The name of this kit item.<br /></p>
	CategoryId        interface{}                `json:"category_id"`         // [Required] <p>The category of this kit item, sync from the category of the main component of this kit item.</p>
	ItemStatus        ItemStatus                 `json:"item_status"`         // [Required] <p>Enumerated type that defines the current status of the item. Applicable values: NORMAL, BANNED, UNLIST,&nbsp;SELLER_DELETE, SHOPEE_DELETE, REVIEWING.<br /></p>
	ItemSku           string                     `json:"item_sku"`            // [Required] <p>An item SKU (stock keeping unit) is an identifier defined by a seller, sometimes called parent SKU. Item SKU can be assigned to an item in Shopee Listings.<br /></p>
	Images            *Images                    `json:"images"`              // [Required] <p>Item images with 1:1 ratio.<br /></p>
	LongImages        *Images                    `json:"long_images"`         // [Required] <p>Item images with 3:4 ratio.<br /></p>
	DescriptionInfo   *GlobalItemDescriptionInfo `json:"description_info"`    // [Required] <p>Rich text description field. Only whitelist sellers can use it.<br /></p>
	Description       string                     `json:"description"`         // [Required] <p>If description_type is normal, description information will be returned through this field, else description will be empty.<br /></p>
	DescriptionType   DescriptionType            `json:"description_type"`    // [Required] <p>Type of description : values: See Data Definition- description_type (normal , extended).<br /></p>
	VideoList         []GlobalItemVideo          `json:"video_list"`          // [Required] <p>Info of video list.<br /></p>
	Attributes        []ItemAttribute            `json:"attributes"`          // [Required] <p>The attributes of this kit item, sync from the attributes of the main component of this kit item.<br /></p>
	Weight            string                     `json:"weight"`              // [Required] <p>The weight of this kit item, the unit is KG.</p>
	Dimension         *Dimension                 `json:"dimension"`           // [Required] <p>The dimension of this kit item.</p>
	BrandInfo         *Brand                     `json:"brand_info"`          // [Required] <p>The brand of this kit item, sync from the brand of the main component of this kit item.<br /></p>
	ModelList         []ProductInfoModel         `json:"model_list"`          // [Required] <p>Model info list, model number at most 9.<br /></p>
	PreOrderInfo      *ItemPreOrder              `json:"pre_order_info"`      // [Required]
	TierVariationList []TierVariation            `json:"tier_variation_list"` // [Required] <p>Variation config of item.<br /></p>
	CreateTime        interface{}                `json:"create_time"`         // [Required]
	Image             *Images                    `json:"image"`               // [Required]
	LogisticInfo      []ProductInfoLogisticInfo  `json:"logistic_info"`       // [Required]
	LongImage         *Images                    `json:"long_image"`          // [Required]
	SyncSetting       *SyncSetting               `json:"sync_setting"`        // [Required]
	UpdateTime        interface{}                `json:"update_time"`         // [Required]
}
type ResponseDataPurchaseLimitInfo struct {
	MinPurchaseLimit interface{} `json:"min_purchase_limit"` // [Required]
}
type ResponseDataSizeChart struct {
	SizeChartId interface{} `json:"size_chart_id"` // [Required] <p>ID of new size chart<br /></p>
}
type ResponseDataSizeChartInfo struct {
	SizeChartId interface{} `json:"size_chart_id"` // [Required]
	SizeChart   string      `json:"size_chart"`    // [Required]
}
type ResponseDataSizeChartLimit struct {
	SizeChartMandatory       bool `json:"size_chart_mandatory"`        // [Required]
	SupportImageSizeChart    bool `json:"support_image_size_chart"`    // [Required]
	SupportTemplateSizeChart bool `json:"support_template_size_chart"` // [Required]
}
type ResponseDataStandardiseTierVariation struct {
	VariationId         int64                                     `json:"variation_id"`          // [Required] <p>Standardise Variation ID<br /></p>
	VariationName       string                                    `json:"variation_name"`        // [Required] <p>Standardise Variation Name<br /></p>
	VariationGroupId    int64                                     `json:"variation_group_id"`    // [Required] <p>Standardise Variation Group ID<br /></p>
	VariationOptionList []StandardiseTierVariationVariationOption `json:"variation_option_list"` // [Required] <p>Standardise Variation Option List<br /></p>
}
type ResponseDataStandardiseTierVariationVariationOption struct {
	ImageId             string      `json:"image_id"`              // [Required]
	ImageUrl            string      `json:"image_url"`             // [Required]
	VariationOptionId   interface{} `json:"variation_option_id"`   // [Required]
	VariationOptionName string      `json:"variation_option_name"` // [Required]
}
type ResponseDataStockInfoV2 struct {
	SummaryInfo  *StockInfoV2SummaryInfo              `json:"summary_info"`  // [Required] <p>stock summary info<br /></p>
	SellerStock  []ResponseDataStockInfoV2SellerStock `json:"seller_stock"`  // [Required] <p>seller stock<br /></p>
	ShopeeStock  []SellerStock                        `json:"shopee_stock"`  // [Required] <p>shopee stock<br /></p>
	AdvanceStock *StockInfoV2AdvanceStock             `json:"advance_stock"` // [Required] <p>Only for PH/VN/ID/MY local selected shops.</p>
}
type ResponseDataStockInfoV2SellerStock struct {
	LocationId string `json:"location_id"` // [Required] <p>location id<br /></p>
	Stock      int64  `json:"stock"`       // [Required] <p>stock<br /></p>
	IfSaleable bool   `json:"if_saleable"` // [Required]
}
type ResponseDataTaxInfo struct {
	Cest        string `json:"cest"`         // [Required]
	MeasureUnit string `json:"measure_unit"` // [Required]
	Ncm         string `json:"ncm"`          // [Required]
	Origin      string `json:"origin"`       // [Required]
}
type ResultDetail struct {
	TitleNotSpamResult                *TitleNotSpamResult                `json:"title_not_spam_result"`                   // [Required] <p>Spam words in title.</p>
	TitleNotExaggerateResult          *TitleNotExaggerateResult          `json:"title_not_exaggerate_result"`             // [Required] <p>Exaggerated words in title.</p>
	TitleIncludeItemOrBrandNameResult *TitleIncludeItemOrBrandNameResult `json:"title_include_item_or_brand_name_result"` // [Required] <p>Recognized product type and brand.</p>
	ImageNotUnfittedResult            *ImageNotUnfittedResult            `json:"image_not_unfitted_result"`               // [Required] <p>Unfitted images.</p>
	ImageNotBlurryResult              *ImageNotUnfittedResult            `json:"image_not_blurry_result"`                 // [Required] <p>Blurry images.</p>
	ImageCleanBackgroundResult        *ImageNotUnfittedResult            `json:"image_clean_background_result"`           // [Required] <p>Images without clean background.</p>
	ImageNotWatermarkedResult         *ImageNotUnfittedResult            `json:"image_not_watermarked_result"`            // [Required] <p>Watermarked images.</p>
}
type SearchAttributeValueListRequest struct {
	AttributeId *int64  `json:"attribute_id,omitempty"` // [Optional]
	Cursor      *int64  `json:"cursor,omitempty"`       // [Optional]
	Limit       *int64  `json:"limit,omitempty"`        // [Optional] <p>The range is 1 to 100</p>
	ValueName   *string `json:"value_name,omitempty"`   // [Optional] <p>search the keywords of the attributes value</p>
}
type SearchAttributeValueListResponse struct {
	BaseResponse                                      // Common response fields
	Response     SearchAttributeValueListResponseData `json:"response"`                // Response data
	DebugMessage string                               `json:"debug_message,omitempty"` //
	Msg          string                               `json:"msg,omitempty"`           //
}
type SearchAttributeValueListResponseData struct {
	ValueList []Value               `json:"value_list"` // [Required]
	PageInfo  *ResponseDataPageInfo `json:"page_info"`  // [Required]
}
type SearchItemRequest struct {
	AttributeStatus *int64       `json:"attribute_status,omitempty" url:"attribute_status,omitempty"` // [Optional] 1:get item lack of requires attribute.   2:get item lack of optional attribute.
	DeboostOnly     *bool        `json:"deboost_only,omitempty" url:"deboost_only,omitempty"`         // [Optional] <p>If deboost_only is true, then API will return items whose deboost is true, if deboost_only is empty or false, then API will return items whose deboost is true and false simultaneously<br /></p>
	ItemName        *string      `json:"item_name,omitempty" url:"item_name,omitempty"`               // [Optional] name of item.
	ItemSku         *string      `json:"item_sku,omitempty" url:"item_sku,omitempty"`                 // [Optional] <p>sku. If you search for item_sku and item_name at the same time, only the results that match item_sku will be returned. If you search for item_sku and attribute_status at the same time, the results that match both item_sku and attribute_status will be returned.<br /></p>
	ItemStatus      []ItemStatus `json:"item_status,omitempty" url:"item_status,omitempty"`           // [Optional] <p>NORMAL/BANNED/UNLIST/<b><font color="#c24f4a">REVIEWING/SELLER_DELETE/SHOPEE_DELETE</font></b></p><p>If you want to search multiple status, please upload the url like this: item_status=NORMAL&amp;item_status=BANNED<br /></p>
	Offset          *string      `json:"offset,omitempty" url:"offset,omitempty"`                     // [Optional] Specifies the starting entry of data to return in the current call. Default is empty. if data is more than one page, the offset can be some entry to start next call.
	PageSize        int64        `json:"page_size" url:"page_size"`                                   // [Required] the size of one page.
}
type SearchItemResponse struct {
	BaseResponse                        // Common response fields
	Response     SearchItemResponseData `json:"response"` // Response data
}
type SearchItemResponseData struct {
	ItemIdList []int64 `json:"item_id_list"` // [Required] List of  item ID.
	TotalCount int64   `json:"total_count"`  // [Required] Total num of items match condation.
	NextOffset string  `json:"next_offset"`  // [Required] If has_next_page is true, this value need set to next request.offset
}
type SearchSspListRequest struct {
	ImageIdList []string `json:"image_id_list,omitempty"` // [Optional] <p>Image IDs used for visually similar SSP search. When at least one image ID is supplied, title is ignored.</p>
	Title       *string  `json:"title,omitempty"`         // [Optional] <p>Title text for SSP search. Required when image_id_list is empty and must contain at least three Unicode characters.</p>
}
type SearchSspListResponse struct {
	BaseResponse                           // Common response fields
	Response     SearchSspListResponseData `json:"response"` // Response data
}
type SearchSspListResponseData struct {
	SspList []SspInfo `json:"ssp_list,omitempty"` // [Optional] <p>The list of SSPs matching the search criteria.</p>
}
type SearchUnpackagedModelListRequest struct {
	Cursor          *string `json:"cursor,omitempty"`            // [Optional] <p>Specifies the starting entry of data to return in the current call. Default is "". If data is more than one page, the cursor can be some entry to start next call.</p>
	ItemId          *int64  `json:"item_id,omitempty"`           // [Optional] <p>Shopee's unique identifier for an item.</p>
	ItemName        *string `json:"item_name,omitempty"`         // [Optional] <p>Name of the item.</p>
	ModelId         *int64  `json:"model_id,omitempty"`          // [Optional] <p>Shopee's unique identifier for a model under item.</p>
	PageSize        int64   `json:"page_size"`                   // [Required] <p>Each result set is returned as a page of entries. Use the "page_size" filters to control the maximum number of entries to retrieve per page (i.e., per call). This integer value is used to specify the maximum number of entries to return in a single "page" of data. The limit of page_size if between 1 and 48.</p>
	UnpackagedSkuId *string `json:"unpackaged_sku_id,omitempty"` // [Optional] <p>Unpackaged SKU ID of the model.</p>
}
type SearchUnpackagedModelListResponse struct {
	BaseResponse                                       // Common response fields
	Response     SearchUnpackagedModelListResponseData `json:"response"` // Response data
}
type SearchUnpackagedModelListResponseData struct {
	TotalCount int64                                        `json:"total_count"` // [Required] <p>Total number of models that match the condition.</p>
	NextCursor string                                       `json:"next_cursor"` // [Required] <p>Pass the next_cursor in the next request as cursor to get the next page data.</p>
	ModelList  []SearchUnpackagedModelListResponseDataModel `json:"model_list"`  // [Required] <p>List of models that match the condition.</p>
}
type SearchUnpackagedModelListResponseDataModel struct {
	ItemId          int64  `json:"item_id"`           // [Required] <p>Shopee's unique identifier for an item.</p>
	ItemName        string `json:"item_name"`         // [Required] <p>Name of the item.</p>
	ModelId         int64  `json:"model_id"`          // [Required] <p>Shopee's unique identifier for a model under item.&nbsp;0 for no model item.</p>
	UnpackagedSkuId string `json:"unpackaged_sku_id"` // [Required] <p>Unpackaged SKU ID of the model.</p>
}
type SellerStock struct {
	LocationId *string `json:"location_id,omitempty"` // [Optional] <p>location id, you can get the location id from v2.shop.get_warehouse_detail api, if seller don't have any warehouse, you don't need to upload this field.<br /></p>
	Stock      int64   `json:"stock"`                 // [Required] <p>stock</p>
}
type SetItemTenureInfoRequest struct {
	ItemId    int64  `json:"item_id"`              // [Required] <p>ID of item which need change tenure.</p>
	TenureKey *int64 `json:"tenure_key,omitempty"` // [Optional] <p>Indicate whether change item sspl tenure, if not pass this field, will not update item sspl tenure.</p>
}
type SetItemTenureInfoResponse struct {
	BaseResponse                               // Common response fields
	Response     SetItemTenureInfoResponseData `json:"response"` // Response data
}
type SetItemTenureInfoResponseData struct {
	ItemId int64 `json:"item_id"` // [Required] <p>Return success update item_id.</p>
}
type SipItemPrice struct {
	ModelId      *int64  `json:"model_id,omitempty"` // [Optional] 0 for no model item.
	SipItemPrice float64 `json:"sip_item_price"`     // [Required] SIP item price.
}
type SizeChartInfo struct {
	SizeChart   *string `json:"size_chart,omitempty"`    // [Optional] <p>ID of size chart image. If you want to remove the image size chart of the item, please pass the "size_chart" empty.<br /></p><p><br /></p><p>You only need to fill out either the image or template. If both are filled, only the template will be kept.<br /></p><p><br /></p><p>Notes: Both CB shops and local shops are supported to set "size_chart".</p>
	SizeChartId *int64  `json:"size_chart_id,omitempty"` // [Optional] <p>ID of template size chart. If you want to remove the template size chart of the item, please pass the "size_chart_id" as 0.</p><p><br /></p><p>You only need to fill out either the image or template. If both are filled, only the template will be kept.<br /></p><p><br /></p><p>Notes: Only local shops are supported to set "size_chart_id", for CB shops please use "size_chart".</p>
}
type SizeChartTable struct {
	ColumnList []Column `json:"column_list"` // [Required] <p>column list of new size chart table. it include one column (measurement) and multiple values (measurement value)<br /></p>
}
type SspInfo struct {
	SspId         *int64                     `json:"ssp_id,omitempty"`         // [Optional] <p>The ID of the Standardized Shop Product (SSP).</p>
	Title         *string                    `json:"title,omitempty"`          // [Optional] <p>The display title of the SSP returned by the search.</p>
	Images        []string                   `json:"images,omitempty"`         // [Optional] <p>Image identifiers associated with the SSP or CSSP.</p>
	CategoryPath  []CategoryPath             `json:"category_path,omitempty"`  // [Optional] <p>The category hierarchy of the SSP.</p>
	Description   *string                    `json:"description,omitempty"`    // [Optional] <p>The SSP description.</p>
	Attributes    []SspInfoAttributes        `json:"attributes,omitempty"`     // [Optional] <p>The attributes associated with the SSP or CSSP.</p>
	Brand         *SspInfoBrand              `json:"brand,omitempty"`          // [Optional] <p>The SSP brand information.</p>
	TierVariation []ProductInfoTierVariation `json:"tier_variation,omitempty"` // [Optional] <p>The tier variation definitions.</p>
	Cssps         []Cssps                    `json:"cssps,omitempty"`          // [Optional] <p>The country-specific products under the SSP.</p>
	ProfileType   *int64                     `json:"profile_type,omitempty"`   // [Optional] <p>The SSP profile type.</p>
}
type SspInfoAttributes struct {
	AttrId          *int64        `json:"attr_id,omitempty"`           // [Optional] <p>The attribute ID.</p>
	AttrName        *string       `json:"attr_name,omitempty"`         // [Optional] <p>Attribute metadata that may be omitted by the current search converter.</p>
	AttrDisplayName *string       `json:"attr_display_name,omitempty"` // [Optional] <p>Attribute metadata that may be omitted by the current search converter.</p>
	AttrValInfo     []AttrValInfo `json:"attr_val_info,omitempty"`     // [Optional] <p>The values of the attribute.</p>
	InputType       *int64        `json:"input_type,omitempty"`        // [Optional] <p>Attribute metadata that may be omitted by the current search converter.</p>
	InputValidator  *int64        `json:"input_validator,omitempty"`   // [Optional] <p>Attribute metadata that may be omitted by the current search converter.</p>
	FormatType      *int64        `json:"format_type,omitempty"`       // [Optional] <p>Attribute metadata that may be omitted by the current search converter.</p>
	DatetimeFormat  *int64        `json:"datetime_format,omitempty"`   // [Optional] <p>Attribute metadata that may be omitted by the current search converter.</p>
}
type SspInfoBrand struct {
	BrandId     *int64  `json:"brand_id,omitempty"`     // [Optional] <p>The brand ID.</p>
	DisplayName *string `json:"display_name,omitempty"` // [Optional] <p>The localized display name.</p>
}
type StandardiseTierVariation struct {
	VariationId         *int64            `json:"variation_id,omitempty"`       // [Optional] <p>standardise tier variation ID<br /></p>
	VariationName       *string           `json:"variation_name,omitempty"`     // [Optional] <p>standardise tier variation name<br /></p>
	VariationGroupId    *int64            `json:"variation_group_id,omitempty"` // [Optional] <p>standardise tier variation group id<br /></p>
	VariationOptionList []VariationOption `json:"variation_option_list"`        // [Required] <p>standardise tier variation option list<br /></p>
}
type StandardiseTierVariationVariationOption struct {
	VariationOptionId   int64  `json:"variation_option_id"`   // [Required] <p>Standardise Option ID<br /></p>
	VariationOptionName string `json:"variation_option_name"` // [Required] <p>Standardise Option Name<br /></p>
	ImageId             string `json:"image_id"`              // [Required] <p>ID of image<br /></p>
	ImageUrl            string `json:"image_url"`             // [Required] <p>URL of image<br /></p>
}
type StandardiseVariation struct {
	VariationId        int64            `json:"variation_id"`         // [Required]
	VariationName      string           `json:"variation_name"`       // [Required]
	VariationGroupList []VariationGroup `json:"variation_group_list"` // [Required]
}
type StdTierVariation struct {
	Id          *uint64                 `json:"id,omitempty"`           // [Optional] <p>Standard variation ID.</p>
	CustomValue *string                 `json:"custom_value,omitempty"` // [Optional] <p>Custom variation name.</p>
	GroupId     *uint64                 `json:"group_id,omitempty"`     // [Optional] <p>Variation group ID.</p>
	ValueList   []StdTierVariationValue `json:"value_list,omitempty"`   // [Optional] <p>Variation values.</p>
}
type StdTierVariationValue struct {
	Id          *uint64 `json:"id,omitempty"`           // [Optional] <p>Standard variation value ID.</p>
	CustomValue *string `json:"custom_value,omitempty"` // [Optional] <p>Custom variation value.</p>
	ImageId     *string `json:"image_id,omitempty"`     // [Optional] <p>Variation value image ID.</p>
}
type StockInfoV2 struct {
	AdvanceStock *AdvanceStock            `json:"advance_stock"` // [Required]
	SellerStock  []StockInfoV2SellerStock `json:"seller_stock"`  // [Required]
	ShopeeStock  []SellerStock            `json:"shopee_stock"`  // [Required]
	SummaryInfo  *SummaryInfo             `json:"summary_info"`  // [Required]
}
type StockInfoV2AdvanceStock struct {
	SellableAdvanceStock  int64 `json:"sellable_advance_stock"`   // [Required] <p>Refers to Advance Fulfillment&nbsp;stock that Seller has shipped out and is available&nbsp;to be used to fulfill an order.<br /></p>
	InTransitAdvanceStock int64 `json:"in_transit_advance_stock"` // [Required] <p>Refers to Advance Fulfillment stock that seller has shipped out and is still in transit and unavailable to be used to fulfill an order.<br /></p>
}
type StockInfoV2SellerStock struct {
	IfSaleable bool        `json:"if_saleable"` // [Required]
	LocationId string      `json:"location_id"` // [Required]
	Stock      interface{} `json:"stock"`       // [Required]
}
type StockInfoV2SummaryInfo struct {
	TotalReservedStock  int64 `json:"total_reserved_stock"`  // [Required] <p>Stock reserved for promotion.<br /></p><p><br /></p><p>Note: For SIP P Item, will return the total reserved stock for P Item and all A Items under the P Item.</p>
	TotalAvailableStock int64 `json:"total_available_stock"` // [Required] <p>Stock can be sold currently<br /></p>
}
type StockLimit struct {
	MinLimit int64 `json:"min_limit"` // [Required] <p>Item count min limit that&nbsp;each kit variations support.</p>
	MaxLimit int64 `json:"max_limit"` // [Required] <p>Item count max limit that&nbsp;each kit variations support.<br /></p>
}
type SuccessItem struct {
	ItemId         int64            `json:"item_id"`         // [Required] <p>Shopee's unique identifier for an item.<br /></p>
	QualityLevel   int64            `json:"quality_level"`   // [Required] <p>Item's latest content quality level. Applicable values:<br />0: NONE (No quality level for item in SELLER_DELETE / SHOPEE_DELETE / BANNED status)<br />1: TO_BE_IMPROVED<br />2: QUALIFIED<br />3: EXCELLENT<br /></p>
	UnfinishedTask []UnfinishedTask `json:"unfinished_task"` // [Required]
}
type SuccessPromotion struct {
	PromotionType        string                `json:"promotion_type"`          // [Required] Promotion type, Applicable values: See Data Definition- PromotionType.
	PromotionId          uint64                `json:"promotion_id"`            // [Required] The identity of item promotion.
	ModelId              int64                 `json:"model_id"`                // [Required] The identity of product model.
	StartTime            int64                 `json:"start_time"`              // [Required] Promotion start tiem.
	EndTime              int64                 `json:"end_time"`                // [Required] Promotion end item.
	PromotionPriceInfo   []PromotionPriceInfo  `json:"promotion_price_info"`    // [Required] Promotion price info.
	PromotionStaging     string                `json:"promotion_staging"`       // [Required] Could be ongoing/upcoming
	PromotionStockInfoV2 *PromotionStockInfoV2 `json:"promotion_stock_info_v2"` // [Required] <p>new promotion stock<br /></p>
}
type SuggestedCategory struct {
	CategoryId           int64  `json:"category_id"`            // [Required] <p>ID for Shopee suggested category.</p>
	CategoryName         string `json:"category_name"`          // [Required] <p>Default name for Shopee suggested category.<br /></p>
	OriginalCategoryName string `json:"original_category_name"` // [Required]
}
type SummaryInfo struct {
	TotalAvailableStock interface{} `json:"total_available_stock"` // [Required]
	TotalReservedStock  interface{} `json:"total_reserved_stock"`  // [Required]
}
type SyncSetting struct {
	AutoSyncDts bool `json:"auto_sync_dts"` // [Required] <p>Auto sync the pre_order setting from main component or not.<br /></p>
}
type Tag struct {
	Kit bool `json:"kit"` // [Required] <p>Indicate if the item is kit item.<br /></p>
}
type TaskDescription struct {
	Format       string      `json:"format"`       // [Required] <p>Text or Transify key, may contain placeholders.</p>
	FormatType   string      `json:"format_type"`  // [Required] <p>plaintext: format is plain text; transifykey: format is a Transify key.</p>
	Placeholders interface{} `json:"placeholders"` // [Required] <p>Values for the placeholders in format. Map key is the placeholder name, value has the same structure as this object (format / format_type / placeholders).</p>
}
type TaxInfo struct {
	Ncm               *string        `json:"ncm,omitempty"`                 // [Optional] <p>Mercosur Common Nomenclature, it is a convention between Mercosur member countries to easily recognize goods, services and productive factors negotiated among themselves.&nbsp;(BR region)<br /></p><p><br />NCM must have 8 digits, OR, if your item doesn't have a NCM enter the value "00"<br /></p>
	SameStateCfop     *string        `json:"same_state_cfop,omitempty"`     // [Optional] Tax Code of Operations and Installments for orders that seller and buyer are in the same state. It identifies a specific operation by category at the time of issuing the invoice.(BR region)
	DiffStateCfop     *string        `json:"diff_state_cfop,omitempty"`     // [Optional] Tax Code of Operations and Installments for orders that seller and buyer are in different states. It identifies a specific operation by category at the time of issuing the invoice.(BR region)
	Csosn             *string        `json:"csosn,omitempty"`               // [Optional] Code of Operation Status – Simples Nacional, code for company operations to identify the origin of the goods and the taxation regime of the operations.(BR region)
	Origin            *string        `json:"origin,omitempty"`              // [Optional] <p>Product source, domestic or foreig (BR region).</p><p>|0 - National, except for those indicated in codes 3, 4, 5, and 8|<br /> |1 - Foreign: Direct import, except for that indicated in code 6|<br /> |2 - Foreign: Acquired in the domestic market, except for that indicated in code 7|<br /> |3 - National: Goods or products with Import Content greater than 40% and less than or equal to 70%|<br /> |4 - National: Produced in compliance with the basic production processes outlined in the legislations cited in the Agreements|<br /> |5 - National: Goods or products with Import Content less than or equal to 40%|<br /> |6 - Foreign: Direct import, without a national equivalent, listed by CAMEX and natural gas|<br /> |7 - Foreign: Acquired in the domestic market, without a national equivalent, listed by CAMEX and natural gas|<br /> |8 - National: Goods or products with Import Content greater than 70%|</p>
	Cest              *string        `json:"cest,omitempty"`                // [Optional] <p>Tax Replacement Specifying Code (CEST), to separate within the same NCM products that do or do not have ICMS tax substitution. (BR region)<br /><br />CEST must have 7 digits, OR, if your item doesn't have a CEST enter the value "00".<br /></p>
	MeasureUnit       *string        `json:"measure_unit,omitempty"`        // [Optional] (BR region)
	TaxType           *TaxType       `json:"tax_type,omitempty"`            // [Optional] <p>tax_type only for TW whitelist shop. Shopee will referred Tax type when substitute sellers for issuing e-receipts to buyers. All variations share the same tax type. The meaning of value:&nbsp;</p><p>0: no tax type</p><p>1: tax-able</p><p>2: tax-free<br /></p>
	Pis               *string        `json:"pis,omitempty"`                 // [Optional] <p>Only for BR shop.</p><p>PIS - Programa de Integração Social (Social Integration Program). It is a government tax to collect resources for the payment of unemployment insurance and other employee related rights.</p><p>PIS % - the tax applied to this product</p>
	Cofins            *string        `json:"cofins,omitempty"`              // [Optional] <p>Only for BR shop.<br /></p><p>COFINS – Contribuição para Financiamento da Seguridade Social (Contribution for Social Security Funding). It&nbsp;is a government tax to collect resources for public health system and social security.</p><p>COFINS&nbsp;% - the tax applied to this product</p>
	IcmsCst           *string        `json:"icms_cst,omitempty"`            // [Optional] <p>Only for BR shop.<br /></p><p>ICMS - Imposto sobre Circulação de Mercadorias e Serviços (Circulation of Goods and Services Tax).&nbsp;</p><p>CST - Código da Situação Tributária (Tax Situation Code) is represented by a combination of 3 numbers with the purpose of demonstrating the origin of a product and determining the form of taxation that will apply to it. Therefore, each digit in the CST Table has a specific meaning: the first digit indicates the origin of the operation, the second digit represents the ICMS taxation on the operation and the third digit provides additional information about the form of taxation.</p>
	PisCofinsCst      *string        `json:"pis_cofins_cst,omitempty"`      // [Optional] <p>Only for BR shop.</p><p>The CST PIS/Cofins is a code on the Electronic Invoice (NF-e) that identifies the tax situation of PIS (Programa de Integração Social) and Cofins (Contribuição para o Financiamento da Seguridade Social) in sales of goods.</p>
	FederalStateTaxes *string        `json:"federal_state_taxes,omitempty"` // [Optional] <p>Only for BR shop.</p><p>Enter the total percentage of the combination of federal, state, and municipal taxes, using up to two decimals.<br /></p>
	OperationType     *OperationType `json:"operation_type,omitempty"`      // [Optional] <p>Only for BR shop.</p><p>1: Retailer</p><p>2: Manufacturer</p>
	ExTipi            *string        `json:"ex_tipi,omitempty"`             // [Optional] <p>Only for BR shop.<br /></p><p>The EXTIPI field in the NF-e (Nota Fiscal Eletrônica) is used to indicate if there's an exception to the IPI (Imposto sobre Produtos Industrializados) tax rate for a specific product.<br /></p>
	FciNum            *string        `json:"fci_num,omitempty"`             // [Optional] <p>Only for BR shop.<br /></p><p>The FCI Control Number is a unique identifier assigned to each import FCI (Import Content Form). It's mandatory on the corresponding NF-e (electronic invoice) to ensure compliance with Brazilian import tax regulations.<br /></p>
	RecopiNum         *string        `json:"recopi_num,omitempty"`          // [Optional] <p>Only for BR shop.</p><p>RECOPI NACIONAL is a Brazilian government system that facilitates the registration and management of tax-exempt operations involving paper destined for printing books, newspapers, and periodicals (known as "papel imune" in Portuguese).</p>
	AdditionalInfo    *string        `json:"additional_info,omitempty"`     // [Optional] <p>Only for BR shop.</p><p>Include relevant information to display on Invoice.</p>
	GroupItemInfo     *GroupItemInfo `json:"group_item_info,omitempty"`     // [Optional] <p>Only for BR shop.</p><p>Required if the item is a group item.</p>
	ExportCfop        *string        `json:"export_cfop,omitempty"`         // [Optional] <p>[BR region]</p><p>7101 - for sales of self-produced goods</p><p>7102 - resale of third-party goods</p>
	VatRate           *string        `json:"vat_rate,omitempty"`            // [Optional] <p>VAT rate for an item created by an AR local shop. Required for each applicable item when AR VAT is enabled and the VAT requirement applies. Submit an allowed rate for the shop as a percentage string, for example <code>21%</code> or <code>10.5%</code>.</p><p>AR request fragment: <code>{&quot;item_list&quot;:[{&quot;tax_info&quot;:{&quot;vat_rate&quot;:&quot;21%&quot;}}]}</code></p>
}
type TenureSetting struct {
	ToggleStatus bool  `json:"toggle_status"` // [Required] <p>Indicate item current open tenure or not, false means not open tenure, true means open tenure.</p>
	TenureKey    int64 `json:"tenure_key"`    // [Required] <p>Indicate item current tenure.</p>
}
type TierVariation struct {
	Name       string                `json:"name"`        // [Required] Variation name
	OptionList []TierVariationOption `json:"option_list"` // [Required] Options of this variation
}
type TierVariationOption struct {
	Image  *FieldImageInfo `json:"image"`  // [Required] Image of this option
	Option string          `json:"option"` // [Required] Option name
}
type TitleCharCount struct {
	MinWords          int64 `json:"min_words"`          // [Required] <p>Minimum characters.</p>
	ExcludeLivestream bool  `json:"exclude_livestream"` // [Required] <p>Whether livestream items are excluded.</p>
}
type TitleIncludeItemOrBrandNameResult struct {
	ProductType string `json:"product_type"` // [Required] <p>Product type.</p>
	BrandName   string `json:"brand_name"`   // [Required] <p>Brand name.</p>
}
type TitleNotExaggerateResult struct {
	ExaggerateWordList []string `json:"exaggerate_word_list"` // [Required] <p>Exaggerated words.</p>
}
type TitleNotSpamResult struct {
	SpamWordCount interface{} `json:"spam_word_count"` // [Required] <p>Map of spam word to its count.</p>
}
type UnfinishedTask struct {
	IssueType  int64  `json:"issue_type"` // [Required] <p>Item's content issue. Applicable values:<br /></p><p>1: TOO_FEW_IMAGES<br />2: WRONG_CATEGORY<br />3: TOO_FEW_ATTRIBUTES_FOR_QUALIFIED<br />4: LACK_OF_SIZE_CHART<br />5: LACK_OF_STANDARD_VARIATION<br />6: LACK_BRAND<br />7: TOO_SHORT_DESCRIPTION<br />8: TOO_SHORT_OR_TOO_LONG_NAME<br />9: WRONG_WEIGHT<br />10: LACK_OF_VIDEO<br />11: TOO_FEW_ATTRIBUTES_FOR_EXCELLENT</p>
	Suggestion string `json:"suggestion"` // [Required] <p>System&nbsp;suggestion for item's content issue. Applicable values:</p><p>Add at least 3 images</p><p>Adopt suggested category<br />Add at least 1 attributes<br />Add size chart<br />Adopt the color or size variation<br />Add brand info<br />Add at least 100 characters or 1 image for desc<br />Add characters for name to 25~100<br />Adopt suggested weight<br />Add video<br />Add at least 3 attributes</p>
}
type UnlinkItemFromSspRequest struct {
	ItemId         int64       `json:"item_id"`          // [Required] <p>The ID of the item.</p>
	ModelCsspPairs []ModelCssp `json:"model_cssp_pairs"` // [Required] <p>Non-empty mappings between item models and CSSPs. Each mapping requires model_id and cssp_id; ssp_id is optional.</p>
}
type UnlinkItemFromSspResponse struct {
	BaseResponse // Common response fields
}
type UnlistItemRequest struct {
	ItemList []UnlistItemRequestItem `json:"item_list"` // [Required] Length should be between 1 to 50.
}
type UnlistItemRequestItem struct {
	ItemId int64 `json:"item_id"` // [Required] Success item id
	Unlist bool  `json:"unlist"`  // [Required] Whether the item is unlisted
}
type UnlistItemResponse struct {
	BaseResponse                        // Common response fields
	Response     UnlistItemResponseData `json:"response"`                // Response data
	DebugMessage string                 `json:"debug_message,omitempty"` //
}
type UnlistItemResponseData struct {
	FailureList []ResponseDataFailure   `json:"failure_list"` // [Required]
	SuccessList []UnlistItemRequestItem `json:"success_list"` // [Required]
}
type UpdateItemRequest struct {
	AttributeList        []Attribute               `json:"attribute_list,omitempty"`         // [Optional] Item attributes.
	AuthorisedBrandId    *int64                    `json:"authorised_brand_id,omitempty"`    // [Optional] <p>ID of authorised reseller brand.<br /></p>
	BcrsSetting          *BcrsSetting              `json:"bcrs_setting,omitempty"`           // [Optional] <p>BCRS container settings for an item without variations, applied to its default model. This field can be updated without sending gtin_code. For an item with variations, a nonempty item-level bcrs_setting returns a parameter error; use v2.product.update_model with model_id and bcrs_setting for each existing model instead. An omitted setting, an empty object, or an empty container_unit_list is treated as not provided and cannot clear existing settings. If is_bcrs is explicitly false, this setting is ignored and the BCRS opt-out policy still applies. Do not submit total_refundable_container_quantity, which is not a request field.</p>
	Brand                *Brand                    `json:"brand,omitempty"`                  // [Optional]
	CategoryId           *int64                    `json:"category_id,omitempty"`            // [Optional] ID of category.
	CertificationInfo    *RequestCertificationInfo `json:"certification_info,omitempty"`     // [Optional] <p>For PH product certification input<br />Required for some category and attribute option</p>
	CompatibilityInfo    *CompatibilityInfo        `json:"compatibility_info,omitempty"`     // [Optional]
	ComplaintPolicy      *ComplaintPolicy          `json:"complaint_policy,omitempty"`       // [Optional] Complaint Policy for item. Only required for local PL sellers, ignored otherwise.
	Condition            *string                   `json:"condition,omitempty"`              // [Optional] Condition of item, could be NEW or USED.
	Description          *string                   `json:"description,omitempty"`            // [Optional] Description of item.
	DescriptionInfo      *DescriptionInfo          `json:"description_info,omitempty"`       // [Optional] New description field. Only whitelist sellers can use it. If you use the field, please upload the description_type=extended otherwise api will return error. If you don't use this field, you don't need to upload the description_type or upload description_type=normal
	DescriptionType      *DescriptionType          `json:"description_type,omitempty"`       // [Optional] Values: See Data Definition- description_type (normal , extended). If you want to use extended_description or change description type ,this field must be inputed
	Dimension            *Dimension                `json:"dimension,omitempty"`              // [Optional] <p>The dimension of this item.</p><p>Updating the dimension of this item will overwrite the dimension of all models under this item.<br /></p>
	DsCatRcmdId          *string                   `json:"ds_cat_rcmd_id,omitempty"`         // [Optional] <p>category recommendation service id<br /></p>
	GtinCode             *string                   `json:"gtin_code,omitempty"`              // [Optional] <p>- GTIN is an identifier for trade items, developed by the international organization GS1.<br />- They have 8 to 14 digits. The most common are UPC, EAN, JAN and ISBN.<br />- GTIN will help boost positioning in online marketing channels like Google and Facebook.<br />- That incorporation with GTIN will also aid in Search and Recommendation in Shopee itself allowing buyers to have higher likelihood of finding one's listing.<br /></p><p><br /></p><p>Note: If you want to set “Item without GTIN”, please pass the gtin_code as "00".<br /><br />The validation rule is based on the value return in gtin_validation_rule" field in v2.product.get_item_limit API</p><p>- Mandatory:&nbsp;This field is required and must contain a correctly formatted GTiN number.</p><p>- Flexible: This field is required and must contain either a correctly formatted GTlN number or "00" to declare that the item/model has no valid GTlN.<br />- Optional: This field is optional and can contain a correctly formatted GTiN number, "00" or be omitted entirely.</p>
	Image                *RequestImage             `json:"image,omitempty"`                  // [Optional] Images of item.
	IsBcrs               *bool                     `json:"is_bcrs,omitempty"`                // [Optional] <p>Whether the item is subject to the Beverage Container Return Scheme (BCRS). true: BCRS item; false: non-BCRS item. Applicable only to eligible shops and items in Singapore. Omit this field when BCRS is not applicable. On an existing item, omission retains the current BCRS value. Setting false is subject to the shop's BCRS opt-out policy; if the update is allowed, existing BCRS container settings are cleared. When false is supplied, bcrs_setting in the same request is ignored. Setting is_bcrs alone does not provide container settings for the item's models.</p>
	ItemDangerous        *int64                    `json:"item_dangerous,omitempty"`         // [Optional] This field is only applicable for local sellers in Indonesia and Malaysia. Use this field to identify whether a product is a dangerous product. 0 for non-dangerous product and 1 for dangerous product. For more information, please visit the market's respective Seller Education Hub.
	ItemId               int64                     `json:"item_id"`                          // [Required] ID of item.
	ItemName             *string                   `json:"item_name,omitempty"`              // [Optional] Item name.
	ItemSku              *string                   `json:"item_sku,omitempty"`               // [Optional] SKU tag for item.
	ItemStatus           *ItemStatus               `json:"item_status,omitempty"`            // [Optional] Item status, could be UNLIST or NORMAL.
	MedicineId           *int64                    `json:"medicine_id,omitempty"`            // [Optional] <p>[For ID、TH、MY local sellers] as a unique identifier for each standardized medicine, the medicine id can only be obtained offline</p>
	PreOrder             *ItemPreOrder             `json:"pre_order,omitempty"`              // [Optional] Pre Order setting.
	PromotionImages      *Image                    `json:"promotion_images,omitempty"`       // [Optional] <p>Promotion Image<br />Currently only allow one promoton image<br />You could set promotion image only if the product images' ratio is 3:4<br /></p>
	PurchaseLimitInfo    *PurchaseLimitInfo        `json:"purchase_limit_info,omitempty"`    // [Optional] <p>purchase limit info</p>
	ScheduledPublishTime *int64                    `json:"scheduled_publish_time,omitempty"` // [Optional] <p>Scheduled publish time of this item:&nbsp;</p><p>1) Can only set scheduled_publish_time for item with UNLIST status</p><p>2) Can only set the time from current time +1hour to current time +90days, and the time is only allowed to be accurate to the minute</p>
	SizeChartInfo        *SizeChartInfo            `json:"size_chart_info,omitempty"`        // [Optional] <p><br /></p>
	TaxInfo              *RequestTaxInfo           `json:"tax_info,omitempty"`               // [Optional] Tax information
	VideoUploadId        []string                  `json:"video_upload_id,omitempty"`        // [Optional] <p>Video upload ID returned from video uploading API.</p><p>If you want to delete it, please pass it with blank.</p>
	Weight               *float64                  `json:"weight,omitempty"`                 // [Optional] <p>The weight of this item, the unit is KG.</p><p>Updating the weight of this item will overwrite the weight of all models under this item.</p>
	Wholesale            []Wholesale               `json:"wholesale,omitempty"`              // [Optional] <p>Wholesale setting.</p><p>If you want to delete it, please pass it with blank.<br /></p>
}
type UpdateItemResponse struct {
	BaseResponse                        // Common response fields
	Response     UpdateItemResponseData `json:"response"`                // Response data
	DebugMessage string                 `json:"debug_message,omitempty"` //
}
type UpdateItemResponseData struct {
	Description       string                            `json:"description"`         // [Required] Item description.
	Weight            float64                           `json:"weight"`              // [Required] <p>The weight of this item, the unit is KG.</p>
	PreOrder          *ItemPreOrder                     `json:"pre_order"`           // [Required]
	ItemName          string                            `json:"item_name"`           // [Required] Item name.
	ItemStatus        ItemStatus                        `json:"item_status"`         // [Required] Item status.
	Images            *Images                           `json:"images"`              // [Required] Item images.
	LogisticInfo      []ResponseDataLogisticInfo        `json:"logistic_info"`       // [Required]
	ItemId            int64                             `json:"item_id"`             // [Required] ID of item.
	CategoryId        int64                             `json:"category_id"`         // [Required] ID of item category.
	Dimension         *Dimension                        `json:"dimension"`           // [Required] <p>The dimension of this item.</p>
	Condition         string                            `json:"condition"`           // [Required] Item condition, could be USED or NEW.
	Brand             *Brand                            `json:"brand"`               // [Required]
	ItemDangerous     int64                             `json:"item_dangerous"`      // [Required] This field is only applicable for local sellers in Indonesia and Malaysia. Use this field to identify whether a product is a dangerous product. 0 for non-dangerous product and 1 for dangerous product. For more information, please visit the market's respective Seller Education Hub.
	ComplaintPolicy   *ResponseDataComplaintPolicy      `json:"complaint_policy"`    // [Required] Complaint policy
	DescriptionInfo   *DescriptionInfo                  `json:"description_info"`    // [Required] New description field. Only whitelist sellers can use it. If you use the field, please upload the description_type=extended otherwise api will return error. If you don't use this field, you don't need to upload the description_type or upload description_type=normal
	DescriptionType   DescriptionType                   `json:"description_type"`    // [Required] Values: See Data Definition- description_type (normal , extended).
	Attribute         []UpdateItemResponseDataAttribute `json:"attribute"`           // [Required]
	ItemSku           string                            `json:"item_sku"`            // [Required]
	SizeChartInfo     *ResponseDataSizeChartInfo        `json:"size_chart_info"`     // [Required]
	TaxInfo           *UpdateItemResponseDataTaxInfo    `json:"tax_info"`            // [Required]
	VideoInfo         []UpdateItemResponseDataVideoInfo `json:"video_info"`          // [Required]
	PurchaseLimitInfo *ResponseDataPurchaseLimitInfo    `json:"purchase_limit_info"` // [Required]
}
type UpdateItemResponseDataAttribute struct {
	AttributeId        interface{}                           `json:"attribute_id"`         // [Required]
	AttributeValueList []ResponseDataAttributeAttributeValue `json:"attribute_value_list"` // [Required]
}
type UpdateItemResponseDataTaxInfo struct {
	TaxType       TaxType `json:"tax_type"`        // [Required]
	Cest          string  `json:"cest"`            // [Required]
	Csosn         string  `json:"csosn"`           // [Required]
	DiffStateCfop string  `json:"diff_state_cfop"` // [Required]
	MeasureUnit   string  `json:"measure_unit"`    // [Required]
	Ncm           string  `json:"ncm"`             // [Required]
	Origin        string  `json:"origin"`          // [Required]
	SameStateCfop string  `json:"same_state_cfop"` // [Required]
}
type UpdateItemResponseDataVideoInfo struct {
	Duration     interface{} `json:"duration"`      // [Required]
	ThumbnailUrl string      `json:"thumbnail_url"` // [Required]
	VideoUrl     string      `json:"video_url"`     // [Required]
}
type UpdateKitItemRequest struct {
	ItemId      int64               `json:"item_id"`                // [Required] <p>ID of kit item.<br /></p>
	ItemSetting *RequestItemSetting `json:"item_setting,omitempty"` // [Optional]
	SyncSetting *SyncSetting        `json:"sync_setting,omitempty"` // [Optional]
}
type UpdateKitItemResponse struct {
	BaseResponse // Common response fields
}
type UpdateModelRequest struct {
	ItemId int64                     `json:"item_id"` // [Required] ID of item
	Model  []UpdateModelRequestModel `json:"model"`   // [Required] Length should be between 1 to 50
}
type UpdateModelRequestModel struct {
	ModelId     int64         `json:"model_id"`               // [Required] ID of model
	ModelSku    *string       `json:"model_sku,omitempty"`    // [Optional] <p>Seller SKU for model, model_sku length information needs to be no more than 100 characters. <b><font color="#c24f4a">CNSC and KRSC sellers are not allowed to update the MPSKU model sku.</font></b></p>
	PreOrder    *ItemPreOrder `json:"pre_order,omitempty"`    // [Optional]
	GtinCode    *string       `json:"gtin_code,omitempty"`    // [Optional] <p>- GTIN is an identifier for trade items, developed by the international organization GS1.<br />- They have 8 to 14 digits. The most common are UPC, EAN, JAN and ISBN.<br />- GTIN will help boost positioning in online marketing channels like Google and Facebook.<br />- That incorporation with GTIN will also aid in Search and Recommendation in Shopee itself allowing buyers to have higher likelihood of finding one's listing.<br /></p><p><br /></p><p>Note: If you want to set “Item without GTIN”, please pass the gtin_code as "00".<br /><br />The validation rule is based on the value return in gtin_validation_rule" field in v2.product.get_item_limit API</p><p>- <b>Mandatory</b>:&nbsp;This field is required and must contain a correctly formatted GTiN number.</p><p>- <b>Flexible</b>: This field is required and must contain either a correctly formatted GTlN number or "00" to declare that the item/model has no valid GTlN.<br />- <b>Optional</b>: This field is optional and can contain a correctly formatted GTiN number, "00" or be omitted entirely.</p>
	ModelStatus *string       `json:"model_status,omitempty"` // [Optional] <p>can be&nbsp;"NORMAL" or "UNAVAILABLE". <b><font color="#c24f4a">Only CNSC and KRSC sellers can set the model_status.</font></b>&nbsp;Normal models can be sold on the buyer's side, and UNAVAILABLE models cannot be sold on the buyer's side.</p>
	Weight      *float64      `json:"weight,omitempty"`       // [Optional] <p>The weight of this model, the unit is KG.</p><p>If don't set the weight of this model, will use the weight of item by default.</p><p>If set the dimension of this model, them must set the weight of this model.</p>
	Dimension   *Dimension    `json:"dimension,omitempty"`    // [Optional] <p>The dimension of this model.</p><p>If don't set the dimension of this model, will use the dimension of item by default.</p>
	BcrsSetting *BcrsSetting  `json:"bcrs_setting,omitempty"` // [Optional] <p>BCRS container settings for this model. The item-level BCRS flag is set through is_bcrs in v2.product.add_item or v2.product.update_item. An omitted setting, an empty object, or an empty container_unit_list is treated as not provided; it cannot clear existing BCRS settings. Do not submit total_refundable_container_quantity, which is not a request field. Identify each existing model by model_id. Use this API to update BCRS container settings for an item with variations; v2.product.update_item only accepts item-level bcrs_setting for an item without variations.</p>
}
type UpdateModelResponse struct {
	BaseResponse        // Common response fields
	DebugMessage string `json:"debug_message,omitempty"` //
}
type UpdatePriceResponseData struct {
	FailureList []UpdatePriceResponseDataFailure `json:"failure_list"` // [Required] Fail model list.
	SuccessList []ItemPrice                      `json:"success_list"` // [Required] Success model list.
}
type UpdatePriceResponseDataFailure struct {
	ModelId      int64  `json:"model_id"`      // [Required] ID of model.
	FailedReason string `json:"failed_reason"` // [Required] Reason for failure.
}
type UpdateSipItemPriceRequest struct {
	ItemId       int64          `json:"item_id"`                  // [Required] ID of item.
	SipItemPrice []SipItemPrice `json:"sip_item_price,omitempty"` // [Optional]
}
type UpdateSipItemPriceResponse struct {
	BaseResponse // Common response fields
}
type UpdateTierVariationRequestModel struct {
	ModelId   int64   `json:"model_id"`   // [Required] <p>ID of model</p>
	TierIndex []int64 `json:"tier_index"` // [Required] <p>Model's tier_variation</p>
}
type Value struct {
	ValueId   int64  `json:"value_id"`   // [Required] <p>The ID of the predefined attributes value.</p>
	ValueName string `json:"value_name"` // [Required] <p>The name of the predefined attributes value.</p>
}
type VariationGroup struct {
	VariationGroupId    int64                           `json:"variation_group_id"`    // [Required]
	VariationGroupName  string                          `json:"variation_group_name"`  // [Required]
	VariationOptionList []VariationGroupVariationOption `json:"variation_option_list"` // [Required]
}
type VariationGroupVariationOption struct {
	VariationOptionId   int64  `json:"variation_option_id"`   // [Required]
	VariationOptionName string `json:"variation_option_name"` // [Required]
}
type VariationOption struct {
	VariationOptionId   *int64  `json:"variation_option_id,omitempty"`   // [Optional] <p>standardise tier variation option ID<br /></p>
	VariationOptionName *string `json:"variation_option_name,omitempty"` // [Optional] <p>standardise tier variation option value<br /></p>
	ImageId             *string `json:"image_id,omitempty"`              // [Optional] <p>ID of image</p>
}
type Vehicle struct {
	BrandId     int64  `json:"brand_id"`     // [Required] <p>ID of the brand.<br /></p>
	BrandName   string `json:"brand_name"`   // [Required] <p>Name of the brand.<br /></p>
	ModelId     int64  `json:"model_id"`     // [Required] <p>ID of the model.<br /></p>
	ModelName   string `json:"model_name"`   // [Required] <p>Name of the model.<br /></p>
	YearId      int64  `json:"year_id"`      // [Required] <p>ID of the year.<br /></p>
	YearName    string `json:"year_name"`    // [Required] <p>Name of the year.<br /></p>
	VersionId   int64  `json:"version_id"`   // [Required] <p>ID of the version.<br /></p>
	VersionName string `json:"version_name"` // [Required] <p>Name of the version.<br /></p>
}
type VehicleInfo struct {
	BrandId   int64  `json:"brand_id"`             // [Required] <p>ID of the brand.</p>
	ModelId   int64  `json:"model_id"`             // [Required] <p>ID of the model.</p>
	YearId    *int64 `json:"year_id,omitempty"`    // [Optional] <p>ID of the year.</p>
	VersionId *int64 `json:"version_id,omitempty"` // [Optional] <p>ID of the version.</p>
}
type VisibilityControl struct {
	IsNewProductPeriod bool `json:"is_new_product_period"` // [Required] <p>Whether the item is in new product period.</p>
}
type WeightLimit struct {
	WeightMandatory bool `json:"weight_mandatory"` // [Required] <p>Whether weight is mandatory or not for the category.</p>
}
type Wholesale struct {
	MinCount  int64   `json:"min_count"`  // [Required] Minimum count of this tier.
	UnitPrice float64 `json:"unit_price"` // [Required] Price of this tier.
	MaxCount  int64   `json:"max_count"`  // [Required] Maximum count of this tier.
}
type Wholesales struct {
	MinCount                 int64   `json:"min_count"`                    // [Required] The min count of this tier wholesale.
	MaxCount                 int64   `json:"max_count"`                    // [Required] The max count of this tier wholesale.
	UnitPrice                float64 `json:"unit_price"`                   // [Required] The current price of the wholesale in the listing currency.If item is in promotion, this price is useless.
	InflatedPriceOfUnitPrice float64 `json:"inflated_price_of_unit_price"` // [Required] The After-tax Price of the wholesale show to buyer.
}
