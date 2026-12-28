package goshopee

type AddTopPicksRequest struct {
	IsActivated bool    `json:"is_activated"` // [Required]
	ItemIdList  []int64 `json:"item_id_list"` // [Required]
	Name        string  `json:"name"`         // [Required]
}
type AddTopPicksResponse struct {
	BaseResponse                         // Common response fields
	Response     AddTopPicksResponseData `json:"response"` // Response data
}
type AddTopPicksResponseData struct {
	IsActivated bool                          `json:"is_activated"` // [Required] <p>whether collection is activated.</p>
	ItemList    []AddTopPicksResponseDataItem `json:"item_list"`    // [Required] <p>The items of top picks</p>
	TopPicksId  int64                         `json:"top_picks_id"` // [Required] <p>Collection id.</p>
	Name        string                        `json:"name"`         // [Required] <p>The title of top picks.</p>
}
type AddTopPicksResponseDataItem struct {
	ItemName                    string  `json:"item_name"`                       // [Required] <p>The name of item.</p>
	ItemId                      int64   `json:"item_id"`                         // [Required] <p>The id of item.</p>
	CurrentPrice                string  `json:"current_price"`                   // [Required] <p>The price before tax of item.</p>
	InflatedPriceOfCurrentPrice float64 `json:"inflated_price_of_current_price"` // [Required] <p>The price after tax of item.</p>
	Sales                       int64   `json:"sales"`                           // [Required] <p>The sales of item.</p>
}
type Collection struct {
	IsActivated bool             `json:"is_activated"` // [Required] whether collection is activated.
	ItemList    []CollectionItem `json:"item_list"`    // [Required] The items of top picks
	TopPicksId  int64            `json:"top_picks_id"` // [Required] collection id.
	Name        string           `json:"name"`         // [Required] The title of  top picks.
}
type CollectionItem struct {
	ItemName                    string `json:"item_name"`                       // [Required] <p>The name of item.</p>
	ItemId                      int64  `json:"item_id"`                         // [Required] <p>The id of item.</p>
	CurrentPrice                string `json:"current_price"`                   // [Required] <p>The price before tax of item.</p>
	InflatedPriceOfCurrentPrice string `json:"inflated_price_of_current_price"` // [Required] <p>The price after tax of item.</p>
	Sales                       int64  `json:"sales"`                           // [Required] <p>The sales of item.</p>
}
type DeleteTopPicksRequest struct {
	TopPicksId int64 `json:"top_picks_id"` // [Required] collection id
}
type DeleteTopPicksResponse struct {
	BaseResponse                            // Common response fields
	Response     DeleteTopPicksResponseData `json:"response"` // Response data
}
type DeleteTopPicksResponseData struct {
	TopPicksId int64 `json:"top_picks_id"` // [Required] collection id
}
type GetTopPicksListResponse struct {
	BaseResponse                             // Common response fields
	Response     GetTopPicksListResponseData `json:"response"` // Response data
}
type GetTopPicksListResponseData struct {
	CollectionList []Collection `json:"collection_list"` // [Required] The top picks list in this shop.
}
type UpdateTopPicksRequest struct {
	IsActivated *bool   `json:"is_activated,omitempty"` // [Optional] if true, we will close other collection and open this collection
	ItemIdList  []int64 `json:"item_id_list,omitempty"` // [Optional] a list of item id, and we will cover old item_ids by new_item_ids
	Name        *string `json:"name,omitempty"`         // [Optional] collection name
	TopPicksId  int64   `json:"top_picks_id"`           // [Required] collection id
}
type UpdateTopPicksResponse struct {
	BaseResponse                            // Common response fields
	Response     UpdateTopPicksResponseData `json:"response"` // Response data
}
type UpdateTopPicksResponseData struct {
	ItemList    []CollectionItem `json:"item_list"`    // [Required] <p>a list of item</p>
	IsActivated bool             `json:"is_activated"` // [Required] <p>whether is activated</p>
	TopPicksId  int64            `json:"top_picks_id"` // [Required] <p>collection id</p>
	Name        string           `json:"name"`         // [Required] <p>collection name</p>
}
