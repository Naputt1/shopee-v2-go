package goshopee

import (
	"context"
)

type ProductService interface {
	// AddItem {"content":"<p>Add a new item.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Add a new item."}]}]}
	// Path: /api/v2/product/add_item
	// https://open.shopee.com/documents/v2/v2.product.add_item?module=89&type=1
	AddItem(ctx context.Context, sid uint64, mid uint64, tok string, req AddItemRequest) (*AddItemResponse, error)
	// AddKitItem Create the kit item by selecting multiple items and setting main component and quantity per kit.
	// Path: /api/v2/product/add_kit_item
	// https://open.shopee.com/documents/v2/v2.product.add_kit_item?module=89&type=1
	AddKitItem(ctx context.Context, sid uint64, mid uint64, tok string, req AddKitItemRequest) (*AddKitItemResponse, error)
	// AddModel {"content":"<p>Add model. More detail please check: https://open.shopee.com/developer-guide/219</p>","raw_content":[{"name":"paragraph","children":[{"data":"Add model. More detail please check: https://open.shopee.com/developer-guide/219"}]}]}
	// Path: /api/v2/product/add_model
	// https://open.shopee.com/documents/v2/v2.product.add_model?module=89&type=1
	AddModel(ctx context.Context, sid uint64, mid uint64, tok string, req AddModelRequest) (*AddModelResponse, error)
	// BatchAddItem {"content":"<p>Create asynchronous task to batch add item</p>","raw_content":[{"name":"paragraph","children":[{"data":"Create asynchronous task to batch add item"}]}]}
	// Path: /api/v2/product/batch_add_item
	// https://open.shopee.com/documents/v2/v2.product.batch_add_item?module=89&type=1
	BatchAddItem(ctx context.Context, sid uint64, mid uint64, tok string, req BatchAddItemRequest) (*BatchAddItemResponse, error)
	// BatchPublishItemToOutletShop {"content":"<p>Create asynchronous task to batch publish outlet item</p>","raw_content":[{"name":"paragraph","children":[{"data":"Create asynchronous task to batch publish outlet item"}]}]}
	// Path: /api/v2/product/batch_publish_item_to_outlet_shop
	// https://open.shopee.com/documents/v2/v2.product.batch_publish_item_to_outlet_shop?module=89&type=1
	BatchPublishItemToOutletShop(ctx context.Context, sid uint64, mid uint64, tok string, req BatchPublishItemToOutletShopRequest) (*BatchPublishItemToOutletShopResponse, error)
	// BatchUpdateOutletPrice {"content":"<p>Create asynchronous task to batch update outlet item's price</p>","raw_content":[{"name":"paragraph","children":[{"data":"Create asynchronous task to batch update outlet item's price"}]}]}
	// Path: /api/v2/product/batch_update_outlet_price
	// https://open.shopee.com/documents/v2/v2.product.batch_update_outlet_price?module=89&type=1
	BatchUpdateOutletPrice(ctx context.Context, sid uint64, mid uint64, tok string, req BatchUpdateOutletPriceRequest) (*BatchUpdateOutletPriceResponse, error)
	// BatchUpdateOutletStock {"content":"<p>Create asynchronous task to batch update outlet stock</p>","raw_content":[{"name":"paragraph","children":[{"data":"Create asynchronous task to batch update outlet stock"}]}]}
	// Path: /api/v2/product/batch_update_outlet_stock
	// https://open.shopee.com/documents/v2/v2.product.batch_update_outlet_stock?module=89&type=1
	BatchUpdateOutletStock(ctx context.Context, sid uint64, mid uint64, tok string, req BatchUpdateOutletStockRequest) (*BatchUpdateOutletStockResponse, error)
	// BoostItem Boost item.
	// Path: /api/v2/product/boost_item
	// https://open.shopee.com/documents/v2/v2.product.boost_item?module=89&type=1
	BoostItem(ctx context.Context, sid uint64, mid uint64, tok string, req BoostItemRequest) (*BoostItemResponse, error)
	// CalculateQualityAndPreview {"content":"<p>Calculate the listing quality with the given item field values in real time, without saving the result. Use it to preview quality before creating an item or before updating fields.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Calculate the listing quality with the given item field values in real time, without saving the result. Use it to preview quality before creating an item or before updating fields."}]}]}
	// Path: /api/v2/product/calculate_quality_and_preview
	// https://open.shopee.com/documents/v2/v2.product.calculate_quality_and_preview?module=89&type=1
	CalculateQualityAndPreview(ctx context.Context, sid uint64, mid uint64, tok string, req CalculateQualityAndPreviewRequest) (*CalculateQualityAndPreviewResponse, error)
	// CategoryRecommend Recommend category by item name.
	// Path: /api/v2/product/category_recommend
	// https://open.shopee.com/documents/v2/v2.product.category_recommend?module=89&type=1
	CategoryRecommend(ctx context.Context, sid uint64, mid uint64, tok string, opt ProductCategoryRecommendRequest) (*ProductCategoryRecommendResponse, error)
	// DeleteItem Use this call to delete a product item.
	// Path: /api/v2/product/delete_item
	// https://open.shopee.com/documents/v2/v2.product.delete_item?module=89&type=1
	DeleteItem(ctx context.Context, sid uint64, mid uint64, tok string, req DeleteItemRequest) (*DeleteItemResponse, error)
	// DeleteModel Delete item model.
	// Path: /api/v2/product/delete_model
	// https://open.shopee.com/documents/v2/v2.product.delete_model?module=89&type=1
	DeleteModel(ctx context.Context, sid uint64, mid uint64, tok string, req DeleteModelRequest) (*DeleteModelResponse, error)
	// GenerateKitImage This API generates a single consolidated image by combining the cover images of all selected items. It is typically used to create a unified product display image for kits or bundles.
	// Path: /api/v2/product/generate_kit_image
	// https://open.shopee.com/documents/v2/v2.product.generate_kit_image?module=89&type=1
	GenerateKitImage(ctx context.Context, sid uint64, mid uint64, tok string, req GenerateKitImageRequest) (*GenerateKitImageResponse, error)
	// GetAitemByPitemId Get the list of A Items under SIP Affiliate Shop corresponding to P Items under SIP Primary Shop.
	// Path: /api/v2/product/get_aitem_by_pitem_id
	// https://open.shopee.com/documents/v2/v2.product.get_aitem_by_pitem_id?module=89&type=1
	GetAitemByPitemId(ctx context.Context, sid uint64, mid uint64, tok string, opt GetAitemByPitemIdRequest) (*GetAitemByPitemIdResponse, error)
	// GetAllVehicleList Use this Open API to get all vehicle list.
	// Path: /api/v2/product/get_all_vehicle_list
	// https://open.shopee.com/documents/v2/v2.product.get_all_vehicle_list?module=89&type=1
	GetAllVehicleList(ctx context.Context, sid uint64, mid uint64, tok string, opt GetAllVehicleListRequest) (*GetAllVehicleListResponse, error)
	// GetAttributeTree Get the attribute tree for categories
	// Path: /api/v2/product/get_attribute_tree
	// https://open.shopee.com/documents/v2/v2.product.get_attribute_tree?module=89&type=1
	GetAttributeTree(ctx context.Context, sid uint64, mid uint64, tok string, opt ProductGetAttributeTreeRequest) (*ProductGetAttributeTreeResponse, error)
	// GetBatchTaskResult {"content":"<p>Query batch task result</p>","raw_content":[{"name":"paragraph","children":[{"data":"Query batch task result"}]}]}
	// Path: /api/v2/product/get_batch_task_result
	// https://open.shopee.com/documents/v2/v2.product.get_batch_task_result?module=89&type=1
	GetBatchTaskResult(ctx context.Context, sid uint64, mid uint64, tok string, req GetBatchTaskResultRequest) (*GetBatchTaskResultResponse, error)
	// GetBoostedList Get boosted item list.
	// Path: /api/v2/product/get_boosted_list
	// https://open.shopee.com/documents/v2/v2.product.get_boosted_list?module=89&type=1
	GetBoostedList(ctx context.Context, sid uint64, mid uint64, tok string) (*GetBoostedListResponse, error)
	// GetBrandList Get the brand data of a leaf category. More detail please check: https://open.shopee.com/developer-guide/209
	// Path: /api/v2/product/get_brand_list
	// https://open.shopee.com/documents/v2/v2.product.get_brand_list?module=89&type=1
	GetBrandList(ctx context.Context, sid uint64, mid uint64, tok string, opt ProductGetBrandListRequest) (*ProductGetBrandListResponse, error)
	// GetCategory Get category tree data. More detail please check https://open.shopee.com/developer-guide/209
	// Path: /api/v2/product/get_category
	// https://open.shopee.com/documents/v2/v2.product.get_category?module=89&type=1
	GetCategory(ctx context.Context, sid uint64, mid uint64, tok string, opt ProductGetCategoryRequest) (*ProductGetCategoryResponse, error)
	// GetComment Use this api to get comment by shop_id, item_id, or comment_id, get up to 1000 comments.
	// Path: /api/v2/product/get_comment
	// https://open.shopee.com/documents/v2/v2.product.get_comment?module=89&type=1
	GetComment(ctx context.Context, sid uint64, mid uint64, tok string, opt GetCommentRequest) (*GetCommentResponse, error)
	// GetDirectItemList get direct item by main item.
	// Path: /api/v2/product/get_direct_item_list
	// https://open.shopee.com/documents/v2/v2.product.get_direct_item_list?module=89&type=1
	GetDirectItemList(ctx context.Context, sid uint64, mid uint64, tok string, opt GetDirectItemListRequest) (*GetDirectItemListResponse, error)
	// GetDirectShopRecommendedPrice get recommend price for direct shop.
	// Path: /api/v2/product/get_direct_shop_recommended_price
	// https://open.shopee.com/documents/v2/v2.product.get_direct_shop_recommended_price?module=89&type=1
	GetDirectShopRecommendedPrice(ctx context.Context, sid uint64, mid uint64, tok string, opt GetDirectShopRecommendedPriceRequest) (*GetDirectShopRecommendedPriceResponse, error)
	// GetImageCategory {"content":"<p>Get image category recognize by AI model</p>","raw_content":[{"name":"paragraph","children":[{"data":"Get image category recognize by AI model"}]}]}
	// Path: /api/v2/product/get_image_category
	// https://open.shopee.com/documents/v2/v2.product.get_image_category?module=89&type=1
	GetImageCategory(ctx context.Context, sid uint64, mid uint64, tok string, opt GetImageCategoryRequest) (*GetImageCategoryResponse, error)
	// GetItemBaseInfo {"content":"<p>Use this api to get basic info of item by item_id list.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Use this api to get basic info of item by item_id list."}]}]}
	// Path: /api/v2/product/get_item_base_info
	// https://open.shopee.com/documents/v2/v2.product.get_item_base_info?module=89&type=1
	GetItemBaseInfo(ctx context.Context, sid uint64, mid uint64, tok string, opt GetItemBaseInfoRequest) (*GetItemBaseInfoResponse, error)
	// GetItemContentDiagnosisResult Get the content quality details (including content quality level, content issues, and system suggestions) for specific product list.
	// Path: /api/v2/product/get_item_content_diagnosis_result
	// https://open.shopee.com/documents/v2/v2.product.get_item_content_diagnosis_result?module=89&type=1
	GetItemContentDiagnosisResult(ctx context.Context, sid uint64, mid uint64, tok string, req GetItemContentDiagnosisResultRequest) (*GetItemContentDiagnosisResultResponse, error)
	// GetItemExtraInfo Use this api to get extra info of item by item_id list.
	// Path: /api/v2/product/get_item_extra_info
	// https://open.shopee.com/documents/v2/v2.product.get_item_extra_info?module=89&type=1
	GetItemExtraInfo(ctx context.Context, sid uint64, mid uint64, tok string, opt GetItemExtraInfoRequest) (*GetItemExtraInfoResponse, error)
	// GetItemLimit Get item upload control.
	// Path: /api/v2/product/get_item_limit
	// https://open.shopee.com/documents/v2/v2.product.get_item_limit?module=89&type=1
	GetItemLimit(ctx context.Context, sid uint64, mid uint64, tok string, opt GetItemLimitRequest) (*GetItemLimitResponse, error)
	// GetItemList Use this call to get a list of items.
	// Path: /api/v2/product/get_item_list
	// https://open.shopee.com/documents/v2/v2.product.get_item_list?module=89&type=1
	GetItemList(ctx context.Context, sid uint64, mid uint64, tok string, opt ProductGetItemListRequest) (*ProductGetItemListResponse, error)
	// GetItemListByContentDiagnosis Query the list of products and their content quality details by content quality level or content issues.
	// Path: /api/v2/product/get_item_list_by_content_diagnosis
	// https://open.shopee.com/documents/v2/v2.product.get_item_list_by_content_diagnosis?module=89&type=1
	GetItemListByContentDiagnosis(ctx context.Context, sid uint64, mid uint64, tok string, req GetItemListByContentDiagnosisRequest) (*GetItemListByContentDiagnosisResponse, error)
	// GetItemPromotion {"content":"<p>Get item promotion info.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Get item promotion info."}]}]}
	// Path: /api/v2/product/get_item_promotion
	// https://open.shopee.com/documents/v2/v2.product.get_item_promotion?module=89&type=1
	GetItemPromotion(ctx context.Context, sid uint64, mid uint64, tok string, opt GetItemPromotionRequest) (*GetItemPromotionResponse, error)
	// GetItemQuality {"content":"<p>Get the listing quality result of an existing item, including quality level, each quality metric and issue details. If the saved result is outdated, it will be recalculated and saved before returning, which takes longer.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Get the listing quality result of an existing item, including quality level, each quality metric and issue details. If the saved result is outdated, it will be recalculated and saved before returning, which takes longer."}]}]}
	// Path: /api/v2/product/get_item_quality
	// https://open.shopee.com/documents/v2/v2.product.get_item_quality?module=89&type=1
	GetItemQuality(ctx context.Context, sid uint64, mid uint64, tok string, opt GetItemQualityRequest) (*GetItemQualityResponse, error)
	// GetItemTenureInfo {"content":"<p>Retrieves the current tenure configuration for an item.</p><p>The item must belong to the authorized shop.&nbsp;</p><p>Response fields:</p><p>response.tenure_setting</p><ul><li>toggle_status: Indicates whether SSPL tenure is enabled for the item.</li><li>tenure_key: The active tenure key. It is 0 when SSPL tenure is not enabled.</li></ul><p>response.metadata</p><ul><li>allow_item_management: Indicates whether the seller is allowed to manage item-level tenure settings.</li><li>sspl_possible_tenures: The tenure keys available for the shop.</li><li>can_change_tenures：Whether seller can change exact tenure plan.<br>&nbsp;</li></ul><p>- If allow_item_management is false, item-level tenure management is unavailable.</p><p>- If allow_item_management is true, you can use the tenure function for the item.</p><p>- If can_change_tenures is false, the tenure keys are fixed by the shop. You can only enable or disable tenure for the item.</p><p>- If can_change_tenures is true, the tenure keys are not fixed by the shop. You can choose which tenure level to enable for the item.</p><p>- For example, if the available tenure keys are [1, 3, 6], setting tenure_key to 1 enables 1-month tenure. Setting it to 3 enables both 1-month and 3-month tenures. Setting it to 6 enables 1-month, 3-month, and 6-month tenures.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Retrieves the current tenure configuration for an item."}]},{"name":"paragraph","children":[{"data":"The item must belong to the authorized shop. "}]},{"name":"paragraph","children":[{"data":"Response fields:"}]},{"name":"paragraph","children":[{"data":"response.tenure_setting"}]},{"attributes":{"listIndent":0,"listType":"bulleted"},"name":"listItem","children":[{"data":"toggle_status: Indicates whether SSPL tenure is enabled for the item."}]},{"attributes":{"listIndent":0,"listType":"bulleted"},"name":"listItem","children":[{"data":"tenure_key: The active tenure key. It is 0 when SSPL tenure is not enabled."}]},{"name":"paragraph","children":[{"data":"response.metadata"}]},{"attributes":{"listIndent":0,"listType":"bulleted"},"name":"listItem","children":[{"data":"allow_item_management: Indicates whether the seller is allowed to manage item-level tenure settings."}]},{"attributes":{"listIndent":0,"listType":"bulleted"},"name":"listItem","children":[{"data":"sspl_possible_tenures: The tenure keys available for the shop."}]},{"attributes":{"listIndent":0,"listType":"bulleted"},"name":"listItem","children":[{"data":"can_change_tenures：Whether seller can change exact tenure plan."},{"name":"softBreak"},{"data":" "}]},{"name":"paragraph","children":[{"data":"- If allow_item_management is false, item-level tenure management is unavailable."}]},{"name":"paragraph","children":[{"data":"- If allow_item_management is true, you can use the tenure function for the item."}]},{"name":"paragraph","children":[{"data":"- If can_change_tenures is false, the tenure keys are fixed by the shop. You can only enable or disable tenure for the item."}]},{"name":"paragraph","children":[{"data":"- If can_change_tenures is true, the tenure keys are not fixed by the shop. You can choose which tenure level to enable for the item."}]},{"name":"paragraph","children":[{"data":"- For example, if the available tenure keys are [1, 3, 6], setting tenure_key to 1 enables 1-month tenure. Setting it to 3 enables both 1-month and 3-month tenures. Setting it to 6 enables 1-month, 3-month, and 6-month tenures."}]}]}
	// Path: /api/v2/product/get_item_tenure_info
	// https://open.shopee.com/documents/v2/v2.product.get_item_tenure_info?module=89&type=1
	GetItemTenureInfo(ctx context.Context, sid uint64, mid uint64, tok string, req GetItemTenureInfoRequest) (*GetItemTenureInfoResponse, error)
	// GetItemViolationInfo get item violation info
	// Path: /api/v2/product/get_item_violation_info
	// https://open.shopee.com/documents/v2/v2.product.get_item_violation_info?module=89&type=1
	GetItemViolationInfo(ctx context.Context, sid uint64, mid uint64, tok string, req GetItemViolationInfoRequest) (*GetItemViolationInfoResponse, error)
	// GetKitItemInfo Get the kit basic information and kit components.
	// Path: /api/v2/product/get_kit_item_info
	// https://open.shopee.com/documents/v2/v2.product.get_kit_item_info?module=89&type=1
	GetKitItemInfo(ctx context.Context, sid uint64, mid uint64, tok string, opt GetKitItemInfoRequest) (*GetKitItemInfoResponse, error)
	// GetKitItemLimit Get the limit of Kit item.
	// Path: /api/v2/product/get_kit_item_limit
	// https://open.shopee.com/documents/v2/v2.product.get_kit_item_limit?module=89&type=1
	GetKitItemLimit(ctx context.Context, sid uint64, mid uint64, tok string, opt GetKitItemLimitRequest) (*GetKitItemLimitResponse, error)
	// GetMainItemList get main item by direct item.
	// Path: /api/v2/product/get_main_item_list
	// https://open.shopee.com/documents/v2/v2.product.get_main_item_list?module=89&type=1
	GetMainItemList(ctx context.Context, sid uint64, mid uint64, tok string, opt GetMainItemListRequest) (*GetMainItemListResponse, error)
	// GetMartItemByOutletItemId {"content":"<p>Get the mapping information between a Mart item and its corresponding outlet item by outlet item ID.</p><p><br>&nbsp;</p>","raw_content":[{"name":"paragraph","children":[{"data":"Get the mapping information between a Mart item and its corresponding outlet item by outlet item ID."}]},{"name":"paragraph","children":[{"name":"softBreak"},{"data":" "}]}]}
	// Path: /api/v2/product/get_mart_item_by_outlet_item_id
	// https://open.shopee.com/documents/v2/v2.product.get_mart_item_by_outlet_item_id?module=89&type=1
	GetMartItemByOutletItemId(ctx context.Context, sid uint64, mid uint64, tok string, req GetMartItemByOutletItemIdRequest) (*GetMartItemByOutletItemIdResponse, error)
	// GetMartItemMappingById Get the mapping information between a Mart item and its corresponding outlet item by item ID.
	// Path: /api/v2/product/get_mart_item_mapping_by_id
	// https://open.shopee.com/documents/v2/v2.product.get_mart_item_mapping_by_id?module=89&type=1
	GetMartItemMappingById(ctx context.Context, sid uint64, mid uint64, tok string, req GetMartItemMappingByIdRequest) (*GetMartItemMappingByIdResponse, error)
	// GetModelList {"content":"<p>Get model list of an item.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Get model list of an item."}]}]}
	// Path: /api/v2/product/get_model_list
	// https://open.shopee.com/documents/v2/v2.product.get_model_list?module=89&type=1
	GetModelList(ctx context.Context, sid uint64, mid uint64, tok string, opt GetModelListRequest) (*GetModelListResponse, error)
	// GetProductCertificationRule Get product certification rule
	// Path: /api/v2/product/get_product_certification_rule
	// https://open.shopee.com/documents/v2/v2.product.get_product_certification_rule?module=89&type=1
	GetProductCertificationRule(ctx context.Context, sid uint64, mid uint64, tok string, req GetProductCertificationRuleRequest) (*GetProductCertificationRuleResponse, error)
	// GetProductLockInfo {"content":"<p>Get the edit lock status of an item, including item level fields, model level fields and logistic channel level locks. Use it to check whether a field can be edited before updating the item.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Get the edit lock status of an item, including item level fields, model level fields and logistic channel level locks. Use it to check whether a field can be edited before updating the item."}]}]}
	// Path: /api/v2/product/get_product_lock_info
	// https://open.shopee.com/documents/v2/v2.product.get_product_lock_info?module=89&type=1
	GetProductLockInfo(ctx context.Context, sid uint64, mid uint64, tok string, opt GetProductLockInfoRequest) (*GetProductLockInfoResponse, error)
	// GetRecommendAttribute Get recommend attributes.
	// Path: /api/v2/product/get_recommend_attribute
	// https://open.shopee.com/documents/v2/v2.product.get_recommend_attribute?module=89&type=1
	GetRecommendAttribute(ctx context.Context, sid uint64, mid uint64, tok string, opt ProductGetRecommendAttributeRequest) (*ProductGetRecommendAttributeResponse, error)
	// GetSizeChartDetail Get new size chart detail. Now only local shop support to use this api to get new size chart detail.
	// Path: /api/v2/product/get_size_chart_detail
	// https://open.shopee.com/documents/v2/v2.product.get_size_chart_detail?module=89&type=1
	GetSizeChartDetail(ctx context.Context, sid uint64, mid uint64, tok string, opt ProductGetSizeChartDetailRequest) (*ProductGetSizeChartDetailResponse, error)
	// GetSizeChartList {"content":"<p>Get new size chart list. Now only support local shop to use new size chart.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Get new size chart list. Now only support local shop to use new size chart."}]}]}
	// Path: /api/v2/product/get_size_chart_list
	// https://open.shopee.com/documents/v2/v2.product.get_size_chart_list?module=89&type=1
	GetSizeChartList(ctx context.Context, sid uint64, mid uint64, tok string, opt ProductGetSizeChartListRequest) (*ProductGetSizeChartListResponse, error)
	// GetSspDetail {"content":"<p>Get the details of an SSP or CSSP. At least one of ssp_id and cssp_id is required, and cssp_id takes priority when both are provided.</p><p>The response covers the product content such as the category path, attributes, brand and variations. Each entry in cssps is a country-specific SSP under the SSP, and its tier_indices point to the selected options of the parent tier_variation.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Get the details of an SSP or CSSP. At least one of ssp_id and cssp_id is required, and cssp_id takes priority when both are provided."}]},{"name":"paragraph","children":[{"data":"The response covers the product content such as the category path, attributes, brand and variations. Each entry in cssps is a country-specific SSP under the SSP, and its tier_indices point to the selected options of the parent tier_variation."}]}]}
	// Path: /api/v2/product/get_ssp_detail
	// https://open.shopee.com/documents/v2/v2.product.get_ssp_detail?module=89&type=1
	GetSspDetail(ctx context.Context, sid uint64, mid uint64, tok string, opt GetSspDetailRequest) (*GetSspDetailResponse, error)
	// GetSspRecommendation {"content":"<p>Get the SSP enrollment recommendations of the authorized shop, separating items that can be enrolled automatically from items that may be enrolled after further action.</p><p>auto_enroll_time is the automatic enrollment time in seconds as a future timestamp, returned for automatic enrollment only.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Get the SSP enrollment recommendations of the authorized shop, separating items that can be enrolled automatically from items that may be enrolled after further action."}]},{"name":"paragraph","children":[{"data":"auto_enroll_time is the automatic enrollment time in seconds as a future timestamp, returned for automatic enrollment only."}]}]}
	// Path: /api/v2/product/get_ssp_recommendation
	// https://open.shopee.com/documents/v2/v2.product.get_ssp_recommendation?module=89&type=1
	GetSspRecommendation(ctx context.Context, sid uint64, mid uint64, tok string) (*GetSspRecommendationResponse, error)
	// GetVariations Get the standardized tier variation defined by Shopee, which is currently a three-layer tree structure.
	// The top layer is variations, the second layer is groups, groups are used to divide options, and the third layer is options.
	// Path: /api/v2/product/get_variation_tree
	// https://open.shopee.com/documents/v2/v2.product.get_variations?module=89&type=1
	GetVariations(ctx context.Context, sid uint64, mid uint64, tok string, opt ProductGetVariationsRequest) (*ProductGetVariationsResponse, error)
	// GetVehicleListByCompatibilityDetail Use this Open API to get vehicle list by brand, model, year, and version.
	// Path: /api/v2/product/get_vehicle_list_by_compatibility_detail
	// https://open.shopee.com/documents/v2/v2.product.get_vehicle_list_by_compatibility_detail?module=89&type=1
	GetVehicleListByCompatibilityDetail(ctx context.Context, sid uint64, mid uint64, tok string, opt GetVehicleListByCompatibilityDetailRequest) (*GetVehicleListByCompatibilityDetailResponse, error)
	// GetWeightRecommendation Get recommended weight. Now only BR shop support to use this api to get recommended weight.
	// Path: /api/v2/product/get_weight_recommendation
	// https://open.shopee.com/documents/v2/v2.product.get_weight_recommendation?module=89&type=1
	GetWeightRecommendation(ctx context.Context, sid uint64, mid uint64, tok string, req GetWeightRecommendationRequest) (*GetWeightRecommendationResponse, error)
	// InitTierVariation {"content":"<p>This API allows you to update the tier structure of a product. Defining only color creates one tier, while color + size creates two tiers (maximum supported). Supported changes include: no tier ↔ one/two tiers, one tier ↔ two/no tier, and two tiers ↔ one/no tier. For details, see Developer Guide. Please wait at least 5 seconds after creating an item before creating variants, as processing may be delayed.</p>","raw_content":[{"name":"paragraph","children":[{"data":"This API allows you to update the tier structure of a product. Defining only color creates one tier, while color + size creates two tiers (maximum supported). Supported changes include: no tier ↔ one/two tiers, one tier ↔ two/no tier, and two tiers ↔ one/no tier. For details, see Developer Guide. Please wait at least 5 seconds after creating an item before creating variants, as processing may be delayed."}]}]}
	// Path: /api/v2/product/init_tier_variation
	// https://open.shopee.com/documents/v2/v2.product.init_tier_variation?module=89&type=1
	InitTierVariation(ctx context.Context, sid uint64, mid uint64, tok string, req ProductInitTierVariationRequest) (*ProductInitTierVariationResponse, error)
	// LinkItemToSsp {"content":"<p>Link one or more models of an item to their country-specific SSPs. item_id and model_cssp_pairs are required, and each pair must contain model_id and cssp_id; ssp_id is optional.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Link one or more models of an item to their country-specific SSPs. item_id and model_cssp_pairs are required, and each pair must contain model_id and cssp_id; ssp_id is optional."}]}]}
	// Path: /api/v2/product/link_item_to_ssp
	// https://open.shopee.com/documents/v2/v2.product.link_item_to_ssp?module=89&type=1
	LinkItemToSsp(ctx context.Context, sid uint64, mid uint64, tok string, req LinkItemToSspRequest) (*LinkItemToSspResponse, error)
	// PublishItemToOutletShop
	// Path: /api/v2/
	// https://open.shopee.com/documents/v2/v2.product.publish_item_to_outlet_shop?module=89&type=1
	PublishItemToOutletShop(ctx context.Context, sid uint64, mid uint64, tok string) (*PublishItemToOutletShopResponse, error)
	// RegisterBrand Use this call to register a brand.
	// Path: /api/v2/product/register_brand
	// https://open.shopee.com/documents/v2/v2.product.register_brand?module=89&type=1
	RegisterBrand(ctx context.Context, sid uint64, mid uint64, tok string, req RegisterBrandRequest) (*RegisterBrandResponse, error)
	// ReplyComment Use this api to reply comments from buyers in batch.
	// Path: /api/v2/product/reply_comment
	// https://open.shopee.com/documents/v2/v2.product.reply_comment?module=89&type=1
	ReplyComment(ctx context.Context, sid uint64, mid uint64, tok string, req ReplyCommentRequest) (*ReplyCommentResponse, error)
	// SearchAttributeValueList this api is for searching attribute value list for attribute with support_search_value flag
	// Path: /api/v2/product/search_attribute_value_list
	// https://open.shopee.com/documents/v2/v2.product.search_attribute_value_list?module=89&type=1
	SearchAttributeValueList(ctx context.Context, sid uint64, mid uint64, tok string, req SearchAttributeValueListRequest) (*SearchAttributeValueListResponse, error)
	// SearchItem Use this call to search item.
	// Path: /api/v2/product/search_item
	// https://open.shopee.com/documents/v2/v2.product.search_item?module=89&type=1
	SearchItem(ctx context.Context, sid uint64, mid uint64, tok string, opt SearchItemRequest) (*SearchItemResponse, error)
	// SearchSspList {"content":"<p>Search SSPs by title or by image. At most 50 results are returned.</p><p>When image_id_list is provided, the search is based on image similarity and title is ignored; otherwise title must contain at least three characters.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Search SSPs by title or by image. At most 50 results are returned."}]},{"name":"paragraph","children":[{"data":"When image_id_list is provided, the search is based on image similarity and title is ignored; otherwise title must contain at least three characters."}]}]}
	// Path: /api/v2/product/search_ssp_list
	// https://open.shopee.com/documents/v2/v2.product.search_ssp_list?module=89&type=1
	SearchSspList(ctx context.Context, sid uint64, mid uint64, tok string, req SearchSspListRequest) (*SearchSspListResponse, error)
	// SearchUnpackagedModelList Use this API to retrieve Unpackaged SKU ID information for items that toggle on logistics channel 30029.
	// Path: /api/v2/product/search_unpackaged_model_list
	// https://open.shopee.com/documents/v2/v2.product.search_unpackaged_model_list?module=89&type=1
	SearchUnpackagedModelList(ctx context.Context, sid uint64, mid uint64, tok string, req SearchUnpackagedModelListRequest) (*SearchUnpackagedModelListResponse, error)
	// SetItemTenureInfo {"content":"<p>Updates the SSPL tenure configuration for an item.</p><ul><li>Method: POST</li></ul><p>Request fields</p><p>item_id, tenure key.<br>Required flag:</p><ul><li>true: Opts the item out of SSPL. tenure_key is ignored.</li><li>false: Cancels the item’s opt-out status.</li></ul><p>tenure_key</p><ul><li>Cancels opt-out and updates the item tenure.</li><li>0: means opt out &nbsp;item tenure.</li></ul><p>Whether to update the tenure is inferred from whether tenure_key is provided.<br>&nbsp;</p><p>- If allow_item_management is false, item-level tenure management is unavailable.</p><p>- If allow_item_management is true, you can use the tenure function for the item.</p><p>- If can_change_tenures is false, the tenure keys are fixed by the shop. You can only enable or disable tenure for the item.</p><p>- If can_change_tenures is true, the tenure keys are not fixed by the shop. You can choose which tenure level to enable for the item.</p><p>- For example, if the available tenure keys are [1, 3, 6], setting tenure_key to 1 enables 1-month tenure. Setting it to 3 enables both 1-month and 3-month tenures. Setting it to 6 enables 1-month, 3-month, and 6-month tenures.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Updates the SSPL tenure configuration for an item."}]},{"attributes":{"listIndent":0,"listType":"bulleted"},"name":"listItem","children":[{"data":"Method: POST"}]},{"name":"paragraph","children":[{"data":"Request fields"}]},{"name":"paragraph","children":[{"data":"item_id, tenure key."},{"name":"softBreak"},{"data":"Required flag:"}]},{"attributes":{"listIndent":0,"listType":"bulleted"},"name":"listItem","children":[{"data":"true: Opts the item out of SSPL. tenure_key is ignored."}]},{"attributes":{"listIndent":0,"listType":"bulleted"},"name":"listItem","children":[{"data":"false: Cancels the item’s opt-out status."}]},{"name":"paragraph","children":[{"data":"tenure_key"}]},{"attributes":{"listIndent":0,"listType":"bulleted"},"name":"listItem","children":[{"data":"Cancels opt-out and updates the item tenure."}]},{"attributes":{"listIndent":0,"listType":"bulleted"},"name":"listItem","children":[{"data":"0: means opt out  item tenure."}]},{"name":"paragraph","children":[{"data":"Whether to update the tenure is inferred from whether tenure_key is provided."},{"name":"softBreak"},{"data":" "}]},{"name":"paragraph","children":[{"data":"- If allow_item_management is false, item-level tenure management is unavailable."}]},{"name":"paragraph","children":[{"data":"- If allow_item_management is true, you can use the tenure function for the item."}]},{"name":"paragraph","children":[{"data":"- If can_change_tenures is false, the tenure keys are fixed by the shop. You can only enable or disable tenure for the item."}]},{"name":"paragraph","children":[{"data":"- If can_change_tenures is true, the tenure keys are not fixed by the shop. You can choose which tenure level to enable for the item."}]},{"name":"paragraph","children":[{"data":"- For example, if the available tenure keys are [1, 3, 6], setting tenure_key to 1 enables 1-month tenure. Setting it to 3 enables both 1-month and 3-month tenures. Setting it to 6 enables 1-month, 3-month, and 6-month tenures."}]}]}
	// Path: /api/v2/product/set_item_tenure_info
	// https://open.shopee.com/documents/v2/v2.product.set_item_tenure_info?module=89&type=1
	SetItemTenureInfo(ctx context.Context, sid uint64, mid uint64, tok string, req SetItemTenureInfoRequest) (*SetItemTenureInfoResponse, error)
	// UnlinkItemFromSsp {"content":"<p>Remove the SSP links of one or more models of an item. item_id and model_cssp_pairs are required, and each pair must contain model_id and cssp_id; ssp_id is optional.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Remove the SSP links of one or more models of an item. item_id and model_cssp_pairs are required, and each pair must contain model_id and cssp_id; ssp_id is optional."}]}]}
	// Path: /api/v2/product/unlink_item_from_ssp
	// https://open.shopee.com/documents/v2/v2.product.unlink_item_from_ssp?module=89&type=1
	UnlinkItemFromSsp(ctx context.Context, sid uint64, mid uint64, tok string, req UnlinkItemFromSspRequest) (*UnlinkItemFromSspResponse, error)
	// UnlistItem Unlist item.
	// Path: /api/v2/product/unlist_item
	// https://open.shopee.com/documents/v2/v2.product.unlist_item?module=89&type=1
	UnlistItem(ctx context.Context, sid uint64, mid uint64, tok string, req UnlistItemRequest) (*UnlistItemResponse, error)
	// UpdateItem {"content":"<p>Update item.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Update item."}]}]}
	// Path: /api/v2/product/update_item
	// https://open.shopee.com/documents/v2/v2.product.update_item?module=89&type=1
	UpdateItem(ctx context.Context, sid uint64, mid uint64, tok string, req UpdateItemRequest) (*UpdateItemResponse, error)
	// UpdateKitItem Update the kit basic information and kit components, only support adding kit variations and updating existing kit variation’s image, price, and model_sku, don’t support deleting existing kit variations and updating the items, main component and quantity per kit of existing kit variations.
	// Path: /api/v2/product/update_kit_item
	// https://open.shopee.com/documents/v2/v2.product.update_kit_item?module=89&type=1
	UpdateKitItem(ctx context.Context, sid uint64, mid uint64, tok string, req UpdateKitItemRequest) (*UpdateKitItemResponse, error)
	// UpdateModel {"content":"<p>Update seller sku/ pre order/ model status for model. BCRS container settings can be updated using model[].bcrs_setting with model_id for each existing model.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Update seller sku/ pre order/ model status for model. BCRS container settings can be updated using model[].bcrs_setting with model_id for each existing model."}]}]}
	// Path: /api/v2/product/update_model
	// https://open.shopee.com/documents/v2/v2.product.update_model?module=89&type=1
	UpdateModel(ctx context.Context, sid uint64, mid uint64, tok string, req UpdateModelRequest) (*UpdateModelResponse, error)
	// UpdatePrice Update price.
	// Path: /api/v2/product/update_price
	// https://open.shopee.com/documents/v2/v2.product.update_price?module=89&type=1
	UpdatePrice(ctx context.Context, sid uint64, mid uint64, tok string, req ProductUpdatePriceRequest) (*ProductUpdatePriceResponse, error)
	// UpdateSipItemPrice Update sip item price.
	// Path: /api/v2/product/update_sip_item_price
	// https://open.shopee.com/documents/v2/v2.product.update_sip_item_price?module=89&type=1
	UpdateSipItemPrice(ctx context.Context, sid uint64, mid uint64, tok string, req UpdateSipItemPriceRequest) (*UpdateSipItemPriceResponse, error)
	// UpdateStock Use this API to update one item_id for each call, but still can support updating multiple model_ids stock of the same item_id (If you need batch modification, please call multiple times)This API will update only "seller_stock".Whenever there is a promotion ongoing or upcoming, the total stock must be larger than or equal to real-time “reserved_stock” promotion stock (Please check v2.get_item_promotion API for more details). Items that are deleted will not be allowed to modify stock.
	// Path: /api/v2/product/update_stock
	// https://open.shopee.com/documents/v2/v2.product.update_stock?module=89&type=1
	UpdateStock(ctx context.Context, sid uint64, mid uint64, tok string, req ProductUpdateStockRequest) (*ProductUpdateStockResponse, error)
	// UpdateTierVariation This api can only be used without changing the tier structure, you can add options, delete options, and update the option image by this api. More detail please check: https://open.shopee.com/developer-guide/219
	// Path: /api/v2/product/update_tier_variation
	// https://open.shopee.com/documents/v2/v2.product.update_tier_variation?module=89&type=1
	UpdateTierVariation(ctx context.Context, sid uint64, mid uint64, tok string, req ProductUpdateTierVariationRequest) (*ProductUpdateTierVariationResponse, error)
}

type ProductServiceOp[T any] struct {
	client *Client[T]
}

// AddItem {"content":"<p>Add a new item.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Add a new item."}]}]}
// Path: /api/v2/product/add_item
// https://open.shopee.com/documents/v2/v2.product.add_item?module=89&type=1
func (s *ProductServiceOp[T]) AddItem(ctx context.Context, sid uint64, mid uint64, tok string, req AddItemRequest) (*AddItemResponse, error) {
	path := "/product/add_item"
	resp := new(AddItemResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// AddKitItem Create the kit item by selecting multiple items and setting main component and quantity per kit.
// Path: /api/v2/product/add_kit_item
// https://open.shopee.com/documents/v2/v2.product.add_kit_item?module=89&type=1
func (s *ProductServiceOp[T]) AddKitItem(ctx context.Context, sid uint64, mid uint64, tok string, req AddKitItemRequest) (*AddKitItemResponse, error) {
	path := "/product/add_kit_item"
	resp := new(AddKitItemResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// AddModel {"content":"<p>Add model. More detail please check: https://open.shopee.com/developer-guide/219</p>","raw_content":[{"name":"paragraph","children":[{"data":"Add model. More detail please check: https://open.shopee.com/developer-guide/219"}]}]}
// Path: /api/v2/product/add_model
// https://open.shopee.com/documents/v2/v2.product.add_model?module=89&type=1
func (s *ProductServiceOp[T]) AddModel(ctx context.Context, sid uint64, mid uint64, tok string, req AddModelRequest) (*AddModelResponse, error) {
	path := "/product/add_model"
	resp := new(AddModelResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// BatchAddItem {"content":"<p>Create asynchronous task to batch add item</p>","raw_content":[{"name":"paragraph","children":[{"data":"Create asynchronous task to batch add item"}]}]}
// Path: /api/v2/product/batch_add_item
// https://open.shopee.com/documents/v2/v2.product.batch_add_item?module=89&type=1
func (s *ProductServiceOp[T]) BatchAddItem(ctx context.Context, sid uint64, mid uint64, tok string, req BatchAddItemRequest) (*BatchAddItemResponse, error) {
	path := "/product/batch_add_item"
	resp := new(BatchAddItemResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// BatchPublishItemToOutletShop {"content":"<p>Create asynchronous task to batch publish outlet item</p>","raw_content":[{"name":"paragraph","children":[{"data":"Create asynchronous task to batch publish outlet item"}]}]}
// Path: /api/v2/product/batch_publish_item_to_outlet_shop
// https://open.shopee.com/documents/v2/v2.product.batch_publish_item_to_outlet_shop?module=89&type=1
func (s *ProductServiceOp[T]) BatchPublishItemToOutletShop(ctx context.Context, sid uint64, mid uint64, tok string, req BatchPublishItemToOutletShopRequest) (*BatchPublishItemToOutletShopResponse, error) {
	path := "/product/batch_publish_item_to_outlet_shop"
	resp := new(BatchPublishItemToOutletShopResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// BatchUpdateOutletPrice {"content":"<p>Create asynchronous task to batch update outlet item's price</p>","raw_content":[{"name":"paragraph","children":[{"data":"Create asynchronous task to batch update outlet item's price"}]}]}
// Path: /api/v2/product/batch_update_outlet_price
// https://open.shopee.com/documents/v2/v2.product.batch_update_outlet_price?module=89&type=1
func (s *ProductServiceOp[T]) BatchUpdateOutletPrice(ctx context.Context, sid uint64, mid uint64, tok string, req BatchUpdateOutletPriceRequest) (*BatchUpdateOutletPriceResponse, error) {
	path := "/product/batch_update_outlet_price"
	resp := new(BatchUpdateOutletPriceResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// BatchUpdateOutletStock {"content":"<p>Create asynchronous task to batch update outlet stock</p>","raw_content":[{"name":"paragraph","children":[{"data":"Create asynchronous task to batch update outlet stock"}]}]}
// Path: /api/v2/product/batch_update_outlet_stock
// https://open.shopee.com/documents/v2/v2.product.batch_update_outlet_stock?module=89&type=1
func (s *ProductServiceOp[T]) BatchUpdateOutletStock(ctx context.Context, sid uint64, mid uint64, tok string, req BatchUpdateOutletStockRequest) (*BatchUpdateOutletStockResponse, error) {
	path := "/product/batch_update_outlet_stock"
	resp := new(BatchUpdateOutletStockResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// BoostItem Boost item.
// Path: /api/v2/product/boost_item
// https://open.shopee.com/documents/v2/v2.product.boost_item?module=89&type=1
func (s *ProductServiceOp[T]) BoostItem(ctx context.Context, sid uint64, mid uint64, tok string, req BoostItemRequest) (*BoostItemResponse, error) {
	path := "/product/boost_item"
	resp := new(BoostItemResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// CalculateQualityAndPreview {"content":"<p>Calculate the listing quality with the given item field values in real time, without saving the result. Use it to preview quality before creating an item or before updating fields.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Calculate the listing quality with the given item field values in real time, without saving the result. Use it to preview quality before creating an item or before updating fields."}]}]}
// Path: /api/v2/product/calculate_quality_and_preview
// https://open.shopee.com/documents/v2/v2.product.calculate_quality_and_preview?module=89&type=1
func (s *ProductServiceOp[T]) CalculateQualityAndPreview(ctx context.Context, sid uint64, mid uint64, tok string, req CalculateQualityAndPreviewRequest) (*CalculateQualityAndPreviewResponse, error) {
	path := "/product/calculate_quality_and_preview"
	resp := new(CalculateQualityAndPreviewResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// CategoryRecommend Recommend category by item name.
// Path: /api/v2/product/category_recommend
// https://open.shopee.com/documents/v2/v2.product.category_recommend?module=89&type=1
func (s *ProductServiceOp[T]) CategoryRecommend(ctx context.Context, sid uint64, mid uint64, tok string, opt ProductCategoryRecommendRequest) (*ProductCategoryRecommendResponse, error) {
	path := "/product/category_recommend"
	resp := new(ProductCategoryRecommendResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// DeleteItem Use this call to delete a product item.
// Path: /api/v2/product/delete_item
// https://open.shopee.com/documents/v2/v2.product.delete_item?module=89&type=1
func (s *ProductServiceOp[T]) DeleteItem(ctx context.Context, sid uint64, mid uint64, tok string, req DeleteItemRequest) (*DeleteItemResponse, error) {
	path := "/product/delete_item"
	resp := new(DeleteItemResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// DeleteModel Delete item model.
// Path: /api/v2/product/delete_model
// https://open.shopee.com/documents/v2/v2.product.delete_model?module=89&type=1
func (s *ProductServiceOp[T]) DeleteModel(ctx context.Context, sid uint64, mid uint64, tok string, req DeleteModelRequest) (*DeleteModelResponse, error) {
	path := "/product/delete_model"
	resp := new(DeleteModelResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// GenerateKitImage This API generates a single consolidated image by combining the cover images of all selected items. It is typically used to create a unified product display image for kits or bundles.
// Path: /api/v2/product/generate_kit_image
// https://open.shopee.com/documents/v2/v2.product.generate_kit_image?module=89&type=1
func (s *ProductServiceOp[T]) GenerateKitImage(ctx context.Context, sid uint64, mid uint64, tok string, req GenerateKitImageRequest) (*GenerateKitImageResponse, error) {
	path := "/product/generate_kit_image"
	resp := new(GenerateKitImageResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// GetAitemByPitemId Get the list of A Items under SIP Affiliate Shop corresponding to P Items under SIP Primary Shop.
// Path: /api/v2/product/get_aitem_by_pitem_id
// https://open.shopee.com/documents/v2/v2.product.get_aitem_by_pitem_id?module=89&type=1
func (s *ProductServiceOp[T]) GetAitemByPitemId(ctx context.Context, sid uint64, mid uint64, tok string, opt GetAitemByPitemIdRequest) (*GetAitemByPitemIdResponse, error) {
	path := "/product/get_aitem_by_pitem_id"
	resp := new(GetAitemByPitemIdResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetAllVehicleList Use this Open API to get all vehicle list.
// Path: /api/v2/product/get_all_vehicle_list
// https://open.shopee.com/documents/v2/v2.product.get_all_vehicle_list?module=89&type=1
func (s *ProductServiceOp[T]) GetAllVehicleList(ctx context.Context, sid uint64, mid uint64, tok string, opt GetAllVehicleListRequest) (*GetAllVehicleListResponse, error) {
	path := "/product/get_all_vehicle_list"
	resp := new(GetAllVehicleListResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetAttributeTree Get the attribute tree for categories
// Path: /api/v2/product/get_attribute_tree
// https://open.shopee.com/documents/v2/v2.product.get_attribute_tree?module=89&type=1
func (s *ProductServiceOp[T]) GetAttributeTree(ctx context.Context, sid uint64, mid uint64, tok string, opt ProductGetAttributeTreeRequest) (*ProductGetAttributeTreeResponse, error) {
	path := "/product/get_attribute_tree"
	resp := new(ProductGetAttributeTreeResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetBatchTaskResult {"content":"<p>Query batch task result</p>","raw_content":[{"name":"paragraph","children":[{"data":"Query batch task result"}]}]}
// Path: /api/v2/product/get_batch_task_result
// https://open.shopee.com/documents/v2/v2.product.get_batch_task_result?module=89&type=1
func (s *ProductServiceOp[T]) GetBatchTaskResult(ctx context.Context, sid uint64, mid uint64, tok string, req GetBatchTaskResultRequest) (*GetBatchTaskResultResponse, error) {
	path := "/product/get_batch_task_result"
	resp := new(GetBatchTaskResultResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// GetBoostedList Get boosted item list.
// Path: /api/v2/product/get_boosted_list
// https://open.shopee.com/documents/v2/v2.product.get_boosted_list?module=89&type=1
func (s *ProductServiceOp[T]) GetBoostedList(ctx context.Context, sid uint64, mid uint64, tok string) (*GetBoostedListResponse, error) {
	path := "/product/get_boosted_list"
	resp := new(GetBoostedListResponse)
	err := s.client.Get(ctx, path, resp, nil, sid, mid, tok)
	return resp, err
}

// GetBrandList Get the brand data of a leaf category. More detail please check: https://open.shopee.com/developer-guide/209
// Path: /api/v2/product/get_brand_list
// https://open.shopee.com/documents/v2/v2.product.get_brand_list?module=89&type=1
func (s *ProductServiceOp[T]) GetBrandList(ctx context.Context, sid uint64, mid uint64, tok string, opt ProductGetBrandListRequest) (*ProductGetBrandListResponse, error) {
	path := "/product/get_brand_list"
	resp := new(ProductGetBrandListResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetCategory Get category tree data. More detail please check https://open.shopee.com/developer-guide/209
// Path: /api/v2/product/get_category
// https://open.shopee.com/documents/v2/v2.product.get_category?module=89&type=1
func (s *ProductServiceOp[T]) GetCategory(ctx context.Context, sid uint64, mid uint64, tok string, opt ProductGetCategoryRequest) (*ProductGetCategoryResponse, error) {
	path := "/product/get_category"
	resp := new(ProductGetCategoryResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetComment Use this api to get comment by shop_id, item_id, or comment_id, get up to 1000 comments.
// Path: /api/v2/product/get_comment
// https://open.shopee.com/documents/v2/v2.product.get_comment?module=89&type=1
func (s *ProductServiceOp[T]) GetComment(ctx context.Context, sid uint64, mid uint64, tok string, opt GetCommentRequest) (*GetCommentResponse, error) {
	path := "/product/get_comment"
	resp := new(GetCommentResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetDirectItemList get direct item by main item.
// Path: /api/v2/product/get_direct_item_list
// https://open.shopee.com/documents/v2/v2.product.get_direct_item_list?module=89&type=1
func (s *ProductServiceOp[T]) GetDirectItemList(ctx context.Context, sid uint64, mid uint64, tok string, opt GetDirectItemListRequest) (*GetDirectItemListResponse, error) {
	path := "/product/get_direct_item_list"
	resp := new(GetDirectItemListResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetDirectShopRecommendedPrice get recommend price for direct shop.
// Path: /api/v2/product/get_direct_shop_recommended_price
// https://open.shopee.com/documents/v2/v2.product.get_direct_shop_recommended_price?module=89&type=1
func (s *ProductServiceOp[T]) GetDirectShopRecommendedPrice(ctx context.Context, sid uint64, mid uint64, tok string, opt GetDirectShopRecommendedPriceRequest) (*GetDirectShopRecommendedPriceResponse, error) {
	path := "/product/get_direct_shop_recommended_price"
	resp := new(GetDirectShopRecommendedPriceResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetImageCategory {"content":"<p>Get image category recognize by AI model</p>","raw_content":[{"name":"paragraph","children":[{"data":"Get image category recognize by AI model"}]}]}
// Path: /api/v2/product/get_image_category
// https://open.shopee.com/documents/v2/v2.product.get_image_category?module=89&type=1
func (s *ProductServiceOp[T]) GetImageCategory(ctx context.Context, sid uint64, mid uint64, tok string, opt GetImageCategoryRequest) (*GetImageCategoryResponse, error) {
	path := "/product/get_image_category"
	resp := new(GetImageCategoryResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetItemBaseInfo {"content":"<p>Use this api to get basic info of item by item_id list.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Use this api to get basic info of item by item_id list."}]}]}
// Path: /api/v2/product/get_item_base_info
// https://open.shopee.com/documents/v2/v2.product.get_item_base_info?module=89&type=1
func (s *ProductServiceOp[T]) GetItemBaseInfo(ctx context.Context, sid uint64, mid uint64, tok string, opt GetItemBaseInfoRequest) (*GetItemBaseInfoResponse, error) {
	path := "/product/get_item_base_info"
	resp := new(GetItemBaseInfoResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetItemContentDiagnosisResult Get the content quality details (including content quality level, content issues, and system suggestions) for specific product list.
// Path: /api/v2/product/get_item_content_diagnosis_result
// https://open.shopee.com/documents/v2/v2.product.get_item_content_diagnosis_result?module=89&type=1
func (s *ProductServiceOp[T]) GetItemContentDiagnosisResult(ctx context.Context, sid uint64, mid uint64, tok string, req GetItemContentDiagnosisResultRequest) (*GetItemContentDiagnosisResultResponse, error) {
	path := "/product/get_item_content_diagnosis_result"
	resp := new(GetItemContentDiagnosisResultResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// GetItemExtraInfo Use this api to get extra info of item by item_id list.
// Path: /api/v2/product/get_item_extra_info
// https://open.shopee.com/documents/v2/v2.product.get_item_extra_info?module=89&type=1
func (s *ProductServiceOp[T]) GetItemExtraInfo(ctx context.Context, sid uint64, mid uint64, tok string, opt GetItemExtraInfoRequest) (*GetItemExtraInfoResponse, error) {
	path := "/product/get_item_extra_info"
	resp := new(GetItemExtraInfoResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetItemLimit Get item upload control.
// Path: /api/v2/product/get_item_limit
// https://open.shopee.com/documents/v2/v2.product.get_item_limit?module=89&type=1
func (s *ProductServiceOp[T]) GetItemLimit(ctx context.Context, sid uint64, mid uint64, tok string, opt GetItemLimitRequest) (*GetItemLimitResponse, error) {
	path := "/product/get_item_limit"
	resp := new(GetItemLimitResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetItemList Use this call to get a list of items.
// Path: /api/v2/product/get_item_list
// https://open.shopee.com/documents/v2/v2.product.get_item_list?module=89&type=1
func (s *ProductServiceOp[T]) GetItemList(ctx context.Context, sid uint64, mid uint64, tok string, opt ProductGetItemListRequest) (*ProductGetItemListResponse, error) {
	path := "/product/get_item_list"
	resp := new(ProductGetItemListResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetItemListByContentDiagnosis Query the list of products and their content quality details by content quality level or content issues.
// Path: /api/v2/product/get_item_list_by_content_diagnosis
// https://open.shopee.com/documents/v2/v2.product.get_item_list_by_content_diagnosis?module=89&type=1
func (s *ProductServiceOp[T]) GetItemListByContentDiagnosis(ctx context.Context, sid uint64, mid uint64, tok string, req GetItemListByContentDiagnosisRequest) (*GetItemListByContentDiagnosisResponse, error) {
	path := "/product/get_item_list_by_content_diagnosis"
	resp := new(GetItemListByContentDiagnosisResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// GetItemPromotion {"content":"<p>Get item promotion info.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Get item promotion info."}]}]}
// Path: /api/v2/product/get_item_promotion
// https://open.shopee.com/documents/v2/v2.product.get_item_promotion?module=89&type=1
func (s *ProductServiceOp[T]) GetItemPromotion(ctx context.Context, sid uint64, mid uint64, tok string, opt GetItemPromotionRequest) (*GetItemPromotionResponse, error) {
	path := "/product/get_item_promotion"
	resp := new(GetItemPromotionResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetItemQuality {"content":"<p>Get the listing quality result of an existing item, including quality level, each quality metric and issue details. If the saved result is outdated, it will be recalculated and saved before returning, which takes longer.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Get the listing quality result of an existing item, including quality level, each quality metric and issue details. If the saved result is outdated, it will be recalculated and saved before returning, which takes longer."}]}]}
// Path: /api/v2/product/get_item_quality
// https://open.shopee.com/documents/v2/v2.product.get_item_quality?module=89&type=1
func (s *ProductServiceOp[T]) GetItemQuality(ctx context.Context, sid uint64, mid uint64, tok string, opt GetItemQualityRequest) (*GetItemQualityResponse, error) {
	path := "/product/get_item_quality"
	resp := new(GetItemQualityResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetItemTenureInfo {"content":"<p>Retrieves the current tenure configuration for an item.</p><p>The item must belong to the authorized shop.&nbsp;</p><p>Response fields:</p><p>response.tenure_setting</p><ul><li>toggle_status: Indicates whether SSPL tenure is enabled for the item.</li><li>tenure_key: The active tenure key. It is 0 when SSPL tenure is not enabled.</li></ul><p>response.metadata</p><ul><li>allow_item_management: Indicates whether the seller is allowed to manage item-level tenure settings.</li><li>sspl_possible_tenures: The tenure keys available for the shop.</li><li>can_change_tenures：Whether seller can change exact tenure plan.<br>&nbsp;</li></ul><p>- If allow_item_management is false, item-level tenure management is unavailable.</p><p>- If allow_item_management is true, you can use the tenure function for the item.</p><p>- If can_change_tenures is false, the tenure keys are fixed by the shop. You can only enable or disable tenure for the item.</p><p>- If can_change_tenures is true, the tenure keys are not fixed by the shop. You can choose which tenure level to enable for the item.</p><p>- For example, if the available tenure keys are [1, 3, 6], setting tenure_key to 1 enables 1-month tenure. Setting it to 3 enables both 1-month and 3-month tenures. Setting it to 6 enables 1-month, 3-month, and 6-month tenures.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Retrieves the current tenure configuration for an item."}]},{"name":"paragraph","children":[{"data":"The item must belong to the authorized shop. "}]},{"name":"paragraph","children":[{"data":"Response fields:"}]},{"name":"paragraph","children":[{"data":"response.tenure_setting"}]},{"attributes":{"listIndent":0,"listType":"bulleted"},"name":"listItem","children":[{"data":"toggle_status: Indicates whether SSPL tenure is enabled for the item."}]},{"attributes":{"listIndent":0,"listType":"bulleted"},"name":"listItem","children":[{"data":"tenure_key: The active tenure key. It is 0 when SSPL tenure is not enabled."}]},{"name":"paragraph","children":[{"data":"response.metadata"}]},{"attributes":{"listIndent":0,"listType":"bulleted"},"name":"listItem","children":[{"data":"allow_item_management: Indicates whether the seller is allowed to manage item-level tenure settings."}]},{"attributes":{"listIndent":0,"listType":"bulleted"},"name":"listItem","children":[{"data":"sspl_possible_tenures: The tenure keys available for the shop."}]},{"attributes":{"listIndent":0,"listType":"bulleted"},"name":"listItem","children":[{"data":"can_change_tenures：Whether seller can change exact tenure plan."},{"name":"softBreak"},{"data":" "}]},{"name":"paragraph","children":[{"data":"- If allow_item_management is false, item-level tenure management is unavailable."}]},{"name":"paragraph","children":[{"data":"- If allow_item_management is true, you can use the tenure function for the item."}]},{"name":"paragraph","children":[{"data":"- If can_change_tenures is false, the tenure keys are fixed by the shop. You can only enable or disable tenure for the item."}]},{"name":"paragraph","children":[{"data":"- If can_change_tenures is true, the tenure keys are not fixed by the shop. You can choose which tenure level to enable for the item."}]},{"name":"paragraph","children":[{"data":"- For example, if the available tenure keys are [1, 3, 6], setting tenure_key to 1 enables 1-month tenure. Setting it to 3 enables both 1-month and 3-month tenures. Setting it to 6 enables 1-month, 3-month, and 6-month tenures."}]}]}
// Path: /api/v2/product/get_item_tenure_info
// https://open.shopee.com/documents/v2/v2.product.get_item_tenure_info?module=89&type=1
func (s *ProductServiceOp[T]) GetItemTenureInfo(ctx context.Context, sid uint64, mid uint64, tok string, req GetItemTenureInfoRequest) (*GetItemTenureInfoResponse, error) {
	path := "/product/get_item_tenure_info"
	resp := new(GetItemTenureInfoResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// GetItemViolationInfo get item violation info
// Path: /api/v2/product/get_item_violation_info
// https://open.shopee.com/documents/v2/v2.product.get_item_violation_info?module=89&type=1
func (s *ProductServiceOp[T]) GetItemViolationInfo(ctx context.Context, sid uint64, mid uint64, tok string, req GetItemViolationInfoRequest) (*GetItemViolationInfoResponse, error) {
	path := "/product/get_item_violation_info"
	resp := new(GetItemViolationInfoResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// GetKitItemInfo Get the kit basic information and kit components.
// Path: /api/v2/product/get_kit_item_info
// https://open.shopee.com/documents/v2/v2.product.get_kit_item_info?module=89&type=1
func (s *ProductServiceOp[T]) GetKitItemInfo(ctx context.Context, sid uint64, mid uint64, tok string, opt GetKitItemInfoRequest) (*GetKitItemInfoResponse, error) {
	path := "/product/get_kit_item_info"
	resp := new(GetKitItemInfoResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetKitItemLimit Get the limit of Kit item.
// Path: /api/v2/product/get_kit_item_limit
// https://open.shopee.com/documents/v2/v2.product.get_kit_item_limit?module=89&type=1
func (s *ProductServiceOp[T]) GetKitItemLimit(ctx context.Context, sid uint64, mid uint64, tok string, opt GetKitItemLimitRequest) (*GetKitItemLimitResponse, error) {
	path := "/product/get_kit_item_limit"
	resp := new(GetKitItemLimitResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetMainItemList get main item by direct item.
// Path: /api/v2/product/get_main_item_list
// https://open.shopee.com/documents/v2/v2.product.get_main_item_list?module=89&type=1
func (s *ProductServiceOp[T]) GetMainItemList(ctx context.Context, sid uint64, mid uint64, tok string, opt GetMainItemListRequest) (*GetMainItemListResponse, error) {
	path := "/product/get_main_item_list"
	resp := new(GetMainItemListResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetMartItemByOutletItemId {"content":"<p>Get the mapping information between a Mart item and its corresponding outlet item by outlet item ID.</p><p><br>&nbsp;</p>","raw_content":[{"name":"paragraph","children":[{"data":"Get the mapping information between a Mart item and its corresponding outlet item by outlet item ID."}]},{"name":"paragraph","children":[{"name":"softBreak"},{"data":" "}]}]}
// Path: /api/v2/product/get_mart_item_by_outlet_item_id
// https://open.shopee.com/documents/v2/v2.product.get_mart_item_by_outlet_item_id?module=89&type=1
func (s *ProductServiceOp[T]) GetMartItemByOutletItemId(ctx context.Context, sid uint64, mid uint64, tok string, req GetMartItemByOutletItemIdRequest) (*GetMartItemByOutletItemIdResponse, error) {
	path := "/product/get_mart_item_by_outlet_item_id"
	resp := new(GetMartItemByOutletItemIdResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// GetMartItemMappingById Get the mapping information between a Mart item and its corresponding outlet item by item ID.
// Path: /api/v2/product/get_mart_item_mapping_by_id
// https://open.shopee.com/documents/v2/v2.product.get_mart_item_mapping_by_id?module=89&type=1
func (s *ProductServiceOp[T]) GetMartItemMappingById(ctx context.Context, sid uint64, mid uint64, tok string, req GetMartItemMappingByIdRequest) (*GetMartItemMappingByIdResponse, error) {
	path := "/product/get_mart_item_mapping_by_id"
	resp := new(GetMartItemMappingByIdResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// GetModelList {"content":"<p>Get model list of an item.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Get model list of an item."}]}]}
// Path: /api/v2/product/get_model_list
// https://open.shopee.com/documents/v2/v2.product.get_model_list?module=89&type=1
func (s *ProductServiceOp[T]) GetModelList(ctx context.Context, sid uint64, mid uint64, tok string, opt GetModelListRequest) (*GetModelListResponse, error) {
	path := "/product/get_model_list"
	resp := new(GetModelListResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetProductCertificationRule Get product certification rule
// Path: /api/v2/product/get_product_certification_rule
// https://open.shopee.com/documents/v2/v2.product.get_product_certification_rule?module=89&type=1
func (s *ProductServiceOp[T]) GetProductCertificationRule(ctx context.Context, sid uint64, mid uint64, tok string, req GetProductCertificationRuleRequest) (*GetProductCertificationRuleResponse, error) {
	path := "/product/get_product_certification_rule"
	resp := new(GetProductCertificationRuleResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// GetProductLockInfo {"content":"<p>Get the edit lock status of an item, including item level fields, model level fields and logistic channel level locks. Use it to check whether a field can be edited before updating the item.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Get the edit lock status of an item, including item level fields, model level fields and logistic channel level locks. Use it to check whether a field can be edited before updating the item."}]}]}
// Path: /api/v2/product/get_product_lock_info
// https://open.shopee.com/documents/v2/v2.product.get_product_lock_info?module=89&type=1
func (s *ProductServiceOp[T]) GetProductLockInfo(ctx context.Context, sid uint64, mid uint64, tok string, opt GetProductLockInfoRequest) (*GetProductLockInfoResponse, error) {
	path := "/product/get_product_lock_info"
	resp := new(GetProductLockInfoResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetRecommendAttribute Get recommend attributes.
// Path: /api/v2/product/get_recommend_attribute
// https://open.shopee.com/documents/v2/v2.product.get_recommend_attribute?module=89&type=1
func (s *ProductServiceOp[T]) GetRecommendAttribute(ctx context.Context, sid uint64, mid uint64, tok string, opt ProductGetRecommendAttributeRequest) (*ProductGetRecommendAttributeResponse, error) {
	path := "/product/get_recommend_attribute"
	resp := new(ProductGetRecommendAttributeResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetSizeChartDetail Get new size chart detail. Now only local shop support to use this api to get new size chart detail.
// Path: /api/v2/product/get_size_chart_detail
// https://open.shopee.com/documents/v2/v2.product.get_size_chart_detail?module=89&type=1
func (s *ProductServiceOp[T]) GetSizeChartDetail(ctx context.Context, sid uint64, mid uint64, tok string, opt ProductGetSizeChartDetailRequest) (*ProductGetSizeChartDetailResponse, error) {
	path := "/product/get_size_chart_detail"
	resp := new(ProductGetSizeChartDetailResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetSizeChartList {"content":"<p>Get new size chart list. Now only support local shop to use new size chart.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Get new size chart list. Now only support local shop to use new size chart."}]}]}
// Path: /api/v2/product/get_size_chart_list
// https://open.shopee.com/documents/v2/v2.product.get_size_chart_list?module=89&type=1
func (s *ProductServiceOp[T]) GetSizeChartList(ctx context.Context, sid uint64, mid uint64, tok string, opt ProductGetSizeChartListRequest) (*ProductGetSizeChartListResponse, error) {
	path := "/product/get_size_chart_list"
	resp := new(ProductGetSizeChartListResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetSspDetail {"content":"<p>Get the details of an SSP or CSSP. At least one of ssp_id and cssp_id is required, and cssp_id takes priority when both are provided.</p><p>The response covers the product content such as the category path, attributes, brand and variations. Each entry in cssps is a country-specific SSP under the SSP, and its tier_indices point to the selected options of the parent tier_variation.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Get the details of an SSP or CSSP. At least one of ssp_id and cssp_id is required, and cssp_id takes priority when both are provided."}]},{"name":"paragraph","children":[{"data":"The response covers the product content such as the category path, attributes, brand and variations. Each entry in cssps is a country-specific SSP under the SSP, and its tier_indices point to the selected options of the parent tier_variation."}]}]}
// Path: /api/v2/product/get_ssp_detail
// https://open.shopee.com/documents/v2/v2.product.get_ssp_detail?module=89&type=1
func (s *ProductServiceOp[T]) GetSspDetail(ctx context.Context, sid uint64, mid uint64, tok string, opt GetSspDetailRequest) (*GetSspDetailResponse, error) {
	path := "/product/get_ssp_detail"
	resp := new(GetSspDetailResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetSspRecommendation {"content":"<p>Get the SSP enrollment recommendations of the authorized shop, separating items that can be enrolled automatically from items that may be enrolled after further action.</p><p>auto_enroll_time is the automatic enrollment time in seconds as a future timestamp, returned for automatic enrollment only.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Get the SSP enrollment recommendations of the authorized shop, separating items that can be enrolled automatically from items that may be enrolled after further action."}]},{"name":"paragraph","children":[{"data":"auto_enroll_time is the automatic enrollment time in seconds as a future timestamp, returned for automatic enrollment only."}]}]}
// Path: /api/v2/product/get_ssp_recommendation
// https://open.shopee.com/documents/v2/v2.product.get_ssp_recommendation?module=89&type=1
func (s *ProductServiceOp[T]) GetSspRecommendation(ctx context.Context, sid uint64, mid uint64, tok string) (*GetSspRecommendationResponse, error) {
	path := "/product/get_ssp_recommendation"
	resp := new(GetSspRecommendationResponse)
	err := s.client.Get(ctx, path, resp, nil, sid, mid, tok)
	return resp, err
}

// GetVariations Get the standardized tier variation defined by Shopee, which is currently a three-layer tree structure.
// The top layer is variations, the second layer is groups, groups are used to divide options, and the third layer is options.
// Path: /api/v2/product/get_variation_tree
// https://open.shopee.com/documents/v2/v2.product.get_variations?module=89&type=1
func (s *ProductServiceOp[T]) GetVariations(ctx context.Context, sid uint64, mid uint64, tok string, opt ProductGetVariationsRequest) (*ProductGetVariationsResponse, error) {
	path := "/product/get_variation_tree"
	resp := new(ProductGetVariationsResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetVehicleListByCompatibilityDetail Use this Open API to get vehicle list by brand, model, year, and version.
// Path: /api/v2/product/get_vehicle_list_by_compatibility_detail
// https://open.shopee.com/documents/v2/v2.product.get_vehicle_list_by_compatibility_detail?module=89&type=1
func (s *ProductServiceOp[T]) GetVehicleListByCompatibilityDetail(ctx context.Context, sid uint64, mid uint64, tok string, opt GetVehicleListByCompatibilityDetailRequest) (*GetVehicleListByCompatibilityDetailResponse, error) {
	path := "/product/get_vehicle_list_by_compatibility_detail"
	resp := new(GetVehicleListByCompatibilityDetailResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetWeightRecommendation Get recommended weight. Now only BR shop support to use this api to get recommended weight.
// Path: /api/v2/product/get_weight_recommendation
// https://open.shopee.com/documents/v2/v2.product.get_weight_recommendation?module=89&type=1
func (s *ProductServiceOp[T]) GetWeightRecommendation(ctx context.Context, sid uint64, mid uint64, tok string, req GetWeightRecommendationRequest) (*GetWeightRecommendationResponse, error) {
	path := "/product/get_weight_recommendation"
	resp := new(GetWeightRecommendationResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// InitTierVariation {"content":"<p>This API allows you to update the tier structure of a product. Defining only color creates one tier, while color + size creates two tiers (maximum supported). Supported changes include: no tier ↔ one/two tiers, one tier ↔ two/no tier, and two tiers ↔ one/no tier. For details, see Developer Guide. Please wait at least 5 seconds after creating an item before creating variants, as processing may be delayed.</p>","raw_content":[{"name":"paragraph","children":[{"data":"This API allows you to update the tier structure of a product. Defining only color creates one tier, while color + size creates two tiers (maximum supported). Supported changes include: no tier ↔ one/two tiers, one tier ↔ two/no tier, and two tiers ↔ one/no tier. For details, see Developer Guide. Please wait at least 5 seconds after creating an item before creating variants, as processing may be delayed."}]}]}
// Path: /api/v2/product/init_tier_variation
// https://open.shopee.com/documents/v2/v2.product.init_tier_variation?module=89&type=1
func (s *ProductServiceOp[T]) InitTierVariation(ctx context.Context, sid uint64, mid uint64, tok string, req ProductInitTierVariationRequest) (*ProductInitTierVariationResponse, error) {
	path := "/product/init_tier_variation"
	resp := new(ProductInitTierVariationResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// LinkItemToSsp {"content":"<p>Link one or more models of an item to their country-specific SSPs. item_id and model_cssp_pairs are required, and each pair must contain model_id and cssp_id; ssp_id is optional.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Link one or more models of an item to their country-specific SSPs. item_id and model_cssp_pairs are required, and each pair must contain model_id and cssp_id; ssp_id is optional."}]}]}
// Path: /api/v2/product/link_item_to_ssp
// https://open.shopee.com/documents/v2/v2.product.link_item_to_ssp?module=89&type=1
func (s *ProductServiceOp[T]) LinkItemToSsp(ctx context.Context, sid uint64, mid uint64, tok string, req LinkItemToSspRequest) (*LinkItemToSspResponse, error) {
	path := "/product/link_item_to_ssp"
	resp := new(LinkItemToSspResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// PublishItemToOutletShop
// Path: /api/v2/
// https://open.shopee.com/documents/v2/v2.product.publish_item_to_outlet_shop?module=89&type=1
func (s *ProductServiceOp[T]) PublishItemToOutletShop(ctx context.Context, sid uint64, mid uint64, tok string) (*PublishItemToOutletShopResponse, error) {
	path := "/"
	resp := new(PublishItemToOutletShopResponse)
	err := s.client.Post(ctx, path, nil, resp, sid, mid, tok)
	return resp, err
}

// RegisterBrand Use this call to register a brand.
// Path: /api/v2/product/register_brand
// https://open.shopee.com/documents/v2/v2.product.register_brand?module=89&type=1
func (s *ProductServiceOp[T]) RegisterBrand(ctx context.Context, sid uint64, mid uint64, tok string, req RegisterBrandRequest) (*RegisterBrandResponse, error) {
	path := "/product/register_brand"
	resp := new(RegisterBrandResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// ReplyComment Use this api to reply comments from buyers in batch.
// Path: /api/v2/product/reply_comment
// https://open.shopee.com/documents/v2/v2.product.reply_comment?module=89&type=1
func (s *ProductServiceOp[T]) ReplyComment(ctx context.Context, sid uint64, mid uint64, tok string, req ReplyCommentRequest) (*ReplyCommentResponse, error) {
	path := "/product/reply_comment"
	resp := new(ReplyCommentResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// SearchAttributeValueList this api is for searching attribute value list for attribute with support_search_value flag
// Path: /api/v2/product/search_attribute_value_list
// https://open.shopee.com/documents/v2/v2.product.search_attribute_value_list?module=89&type=1
func (s *ProductServiceOp[T]) SearchAttributeValueList(ctx context.Context, sid uint64, mid uint64, tok string, req SearchAttributeValueListRequest) (*SearchAttributeValueListResponse, error) {
	path := "/product/search_attribute_value_list"
	resp := new(SearchAttributeValueListResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// SearchItem Use this call to search item.
// Path: /api/v2/product/search_item
// https://open.shopee.com/documents/v2/v2.product.search_item?module=89&type=1
func (s *ProductServiceOp[T]) SearchItem(ctx context.Context, sid uint64, mid uint64, tok string, opt SearchItemRequest) (*SearchItemResponse, error) {
	path := "/product/search_item"
	resp := new(SearchItemResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// SearchSspList {"content":"<p>Search SSPs by title or by image. At most 50 results are returned.</p><p>When image_id_list is provided, the search is based on image similarity and title is ignored; otherwise title must contain at least three characters.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Search SSPs by title or by image. At most 50 results are returned."}]},{"name":"paragraph","children":[{"data":"When image_id_list is provided, the search is based on image similarity and title is ignored; otherwise title must contain at least three characters."}]}]}
// Path: /api/v2/product/search_ssp_list
// https://open.shopee.com/documents/v2/v2.product.search_ssp_list?module=89&type=1
func (s *ProductServiceOp[T]) SearchSspList(ctx context.Context, sid uint64, mid uint64, tok string, req SearchSspListRequest) (*SearchSspListResponse, error) {
	path := "/product/search_ssp_list"
	resp := new(SearchSspListResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// SearchUnpackagedModelList Use this API to retrieve Unpackaged SKU ID information for items that toggle on logistics channel 30029.
// Path: /api/v2/product/search_unpackaged_model_list
// https://open.shopee.com/documents/v2/v2.product.search_unpackaged_model_list?module=89&type=1
func (s *ProductServiceOp[T]) SearchUnpackagedModelList(ctx context.Context, sid uint64, mid uint64, tok string, req SearchUnpackagedModelListRequest) (*SearchUnpackagedModelListResponse, error) {
	path := "/product/search_unpackaged_model_list"
	resp := new(SearchUnpackagedModelListResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// SetItemTenureInfo {"content":"<p>Updates the SSPL tenure configuration for an item.</p><ul><li>Method: POST</li></ul><p>Request fields</p><p>item_id, tenure key.<br>Required flag:</p><ul><li>true: Opts the item out of SSPL. tenure_key is ignored.</li><li>false: Cancels the item’s opt-out status.</li></ul><p>tenure_key</p><ul><li>Cancels opt-out and updates the item tenure.</li><li>0: means opt out &nbsp;item tenure.</li></ul><p>Whether to update the tenure is inferred from whether tenure_key is provided.<br>&nbsp;</p><p>- If allow_item_management is false, item-level tenure management is unavailable.</p><p>- If allow_item_management is true, you can use the tenure function for the item.</p><p>- If can_change_tenures is false, the tenure keys are fixed by the shop. You can only enable or disable tenure for the item.</p><p>- If can_change_tenures is true, the tenure keys are not fixed by the shop. You can choose which tenure level to enable for the item.</p><p>- For example, if the available tenure keys are [1, 3, 6], setting tenure_key to 1 enables 1-month tenure. Setting it to 3 enables both 1-month and 3-month tenures. Setting it to 6 enables 1-month, 3-month, and 6-month tenures.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Updates the SSPL tenure configuration for an item."}]},{"attributes":{"listIndent":0,"listType":"bulleted"},"name":"listItem","children":[{"data":"Method: POST"}]},{"name":"paragraph","children":[{"data":"Request fields"}]},{"name":"paragraph","children":[{"data":"item_id, tenure key."},{"name":"softBreak"},{"data":"Required flag:"}]},{"attributes":{"listIndent":0,"listType":"bulleted"},"name":"listItem","children":[{"data":"true: Opts the item out of SSPL. tenure_key is ignored."}]},{"attributes":{"listIndent":0,"listType":"bulleted"},"name":"listItem","children":[{"data":"false: Cancels the item’s opt-out status."}]},{"name":"paragraph","children":[{"data":"tenure_key"}]},{"attributes":{"listIndent":0,"listType":"bulleted"},"name":"listItem","children":[{"data":"Cancels opt-out and updates the item tenure."}]},{"attributes":{"listIndent":0,"listType":"bulleted"},"name":"listItem","children":[{"data":"0: means opt out  item tenure."}]},{"name":"paragraph","children":[{"data":"Whether to update the tenure is inferred from whether tenure_key is provided."},{"name":"softBreak"},{"data":" "}]},{"name":"paragraph","children":[{"data":"- If allow_item_management is false, item-level tenure management is unavailable."}]},{"name":"paragraph","children":[{"data":"- If allow_item_management is true, you can use the tenure function for the item."}]},{"name":"paragraph","children":[{"data":"- If can_change_tenures is false, the tenure keys are fixed by the shop. You can only enable or disable tenure for the item."}]},{"name":"paragraph","children":[{"data":"- If can_change_tenures is true, the tenure keys are not fixed by the shop. You can choose which tenure level to enable for the item."}]},{"name":"paragraph","children":[{"data":"- For example, if the available tenure keys are [1, 3, 6], setting tenure_key to 1 enables 1-month tenure. Setting it to 3 enables both 1-month and 3-month tenures. Setting it to 6 enables 1-month, 3-month, and 6-month tenures."}]}]}
// Path: /api/v2/product/set_item_tenure_info
// https://open.shopee.com/documents/v2/v2.product.set_item_tenure_info?module=89&type=1
func (s *ProductServiceOp[T]) SetItemTenureInfo(ctx context.Context, sid uint64, mid uint64, tok string, req SetItemTenureInfoRequest) (*SetItemTenureInfoResponse, error) {
	path := "/product/set_item_tenure_info"
	resp := new(SetItemTenureInfoResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// UnlinkItemFromSsp {"content":"<p>Remove the SSP links of one or more models of an item. item_id and model_cssp_pairs are required, and each pair must contain model_id and cssp_id; ssp_id is optional.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Remove the SSP links of one or more models of an item. item_id and model_cssp_pairs are required, and each pair must contain model_id and cssp_id; ssp_id is optional."}]}]}
// Path: /api/v2/product/unlink_item_from_ssp
// https://open.shopee.com/documents/v2/v2.product.unlink_item_from_ssp?module=89&type=1
func (s *ProductServiceOp[T]) UnlinkItemFromSsp(ctx context.Context, sid uint64, mid uint64, tok string, req UnlinkItemFromSspRequest) (*UnlinkItemFromSspResponse, error) {
	path := "/product/unlink_item_from_ssp"
	resp := new(UnlinkItemFromSspResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// UnlistItem Unlist item.
// Path: /api/v2/product/unlist_item
// https://open.shopee.com/documents/v2/v2.product.unlist_item?module=89&type=1
func (s *ProductServiceOp[T]) UnlistItem(ctx context.Context, sid uint64, mid uint64, tok string, req UnlistItemRequest) (*UnlistItemResponse, error) {
	path := "/product/unlist_item"
	resp := new(UnlistItemResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// UpdateItem {"content":"<p>Update item.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Update item."}]}]}
// Path: /api/v2/product/update_item
// https://open.shopee.com/documents/v2/v2.product.update_item?module=89&type=1
func (s *ProductServiceOp[T]) UpdateItem(ctx context.Context, sid uint64, mid uint64, tok string, req UpdateItemRequest) (*UpdateItemResponse, error) {
	path := "/product/update_item"
	resp := new(UpdateItemResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// UpdateKitItem Update the kit basic information and kit components, only support adding kit variations and updating existing kit variation’s image, price, and model_sku, don’t support deleting existing kit variations and updating the items, main component and quantity per kit of existing kit variations.
// Path: /api/v2/product/update_kit_item
// https://open.shopee.com/documents/v2/v2.product.update_kit_item?module=89&type=1
func (s *ProductServiceOp[T]) UpdateKitItem(ctx context.Context, sid uint64, mid uint64, tok string, req UpdateKitItemRequest) (*UpdateKitItemResponse, error) {
	path := "/product/update_kit_item"
	resp := new(UpdateKitItemResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// UpdateModel {"content":"<p>Update seller sku/ pre order/ model status for model. BCRS container settings can be updated using model[].bcrs_setting with model_id for each existing model.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Update seller sku/ pre order/ model status for model. BCRS container settings can be updated using model[].bcrs_setting with model_id for each existing model."}]}]}
// Path: /api/v2/product/update_model
// https://open.shopee.com/documents/v2/v2.product.update_model?module=89&type=1
func (s *ProductServiceOp[T]) UpdateModel(ctx context.Context, sid uint64, mid uint64, tok string, req UpdateModelRequest) (*UpdateModelResponse, error) {
	path := "/product/update_model"
	resp := new(UpdateModelResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// UpdatePrice Update price.
// Path: /api/v2/product/update_price
// https://open.shopee.com/documents/v2/v2.product.update_price?module=89&type=1
func (s *ProductServiceOp[T]) UpdatePrice(ctx context.Context, sid uint64, mid uint64, tok string, req ProductUpdatePriceRequest) (*ProductUpdatePriceResponse, error) {
	path := "/product/update_price"
	resp := new(ProductUpdatePriceResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// UpdateSipItemPrice Update sip item price.
// Path: /api/v2/product/update_sip_item_price
// https://open.shopee.com/documents/v2/v2.product.update_sip_item_price?module=89&type=1
func (s *ProductServiceOp[T]) UpdateSipItemPrice(ctx context.Context, sid uint64, mid uint64, tok string, req UpdateSipItemPriceRequest) (*UpdateSipItemPriceResponse, error) {
	path := "/product/update_sip_item_price"
	resp := new(UpdateSipItemPriceResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// UpdateStock Use this API to update one item_id for each call, but still can support updating multiple model_ids stock of the same item_id (If you need batch modification, please call multiple times)This API will update only "seller_stock".Whenever there is a promotion ongoing or upcoming, the total stock must be larger than or equal to real-time “reserved_stock” promotion stock (Please check v2.get_item_promotion API for more details). Items that are deleted will not be allowed to modify stock.
// Path: /api/v2/product/update_stock
// https://open.shopee.com/documents/v2/v2.product.update_stock?module=89&type=1
func (s *ProductServiceOp[T]) UpdateStock(ctx context.Context, sid uint64, mid uint64, tok string, req ProductUpdateStockRequest) (*ProductUpdateStockResponse, error) {
	path := "/product/update_stock"
	resp := new(ProductUpdateStockResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// UpdateTierVariation This api can only be used without changing the tier structure, you can add options, delete options, and update the option image by this api. More detail please check: https://open.shopee.com/developer-guide/219
// Path: /api/v2/product/update_tier_variation
// https://open.shopee.com/documents/v2/v2.product.update_tier_variation?module=89&type=1
func (s *ProductServiceOp[T]) UpdateTierVariation(ctx context.Context, sid uint64, mid uint64, tok string, req ProductUpdateTierVariationRequest) (*ProductUpdateTierVariationResponse, error) {
	path := "/product/update_tier_variation"
	resp := new(ProductUpdateTierVariationResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}
