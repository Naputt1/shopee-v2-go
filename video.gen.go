package goshopee

import (
	"context"
)

type VideoService interface {
	// DeleteVideo Use this API to delete video. You can delete the video for both draft and post status.
	// Path: /api/v2/video/delete_video
	// https://open.shopee.com/documents/v2/v2.video.delete_video?module=129&type=1
	DeleteVideo(ctx context.Context, sid uint64, mid uint64, tok string, req DeleteVideoRequest) (*DeleteVideoResponse, error)
	// EditVideoInfo {"content":"<p>You need to call v2.media.init_video_upload, v2.media.upload_video_part, and v2.media.complete_video_upload to upload the video, and call the v2.media.get_video_upload_result to get the video_upload_id of uploaded video first, then call this API to set video post information. After submit, the video is still draft status, you need to call v2.video.post_video to post the video to Shopee Video. You can only set and update post information before the video is post.</p>","raw_content":[{"name":"paragraph","children":[{"data":"You need to call v2.media.init_video_upload, v2.media.upload_video_part, and v2.media.complete_video_upload to upload the video, and call the v2.media.get_video_upload_result to get the video_upload_id of uploaded video first, then call this API to set video post information. After submit, the video is still draft status, you need to call v2.video.post_video to post the video to Shopee Video. You can only set and update post information before the video is post."}]}]}
	// Path: /api/v2/video/edit_video_info
	// https://open.shopee.com/documents/v2/v2.video.edit_video_info?module=129&type=1
	EditVideoInfo(ctx context.Context, sid uint64, mid uint64, tok string, req EditVideoInfoRequest) (*EditVideoInfoResponse, error)
	// GetAffiliatePdpVideoList {"content":"<p>List affiliate videos linked to this shop's products that are candidates for product detail pages (PDPs) or have been removed by the shop. Candidate data comes from the previous day's snapshot. Use get_product_page_video_eligibility to check the current status before taking action.</p>","raw_content":[{"name":"paragraph","children":[{"data":"List affiliate videos linked to this shop's products that are candidates for product detail pages (PDPs) or have been removed by the shop. Candidate data comes from the previous day's snapshot. Use get_product_page_video_eligibility to check the current status before taking action."}]}]}
	// Path: /api/v2/video/get_affiliate_pdp_video_list
	// https://open.shopee.com/documents/v2/v2.video.get_affiliate_pdp_video_list?module=129&type=1
	GetAffiliatePdpVideoList(ctx context.Context, sid uint64, mid uint64, tok string, opt GetAffiliatePdpVideoListRequest) (*GetAffiliatePdpVideoListResponse, error)
	// GetCoverList You need to call v2.media.init_video_upload, v2.media.upload_video_part, and v2.media.complete_video_upload to upload the video, and call the v2.media.get_video_upload_result to get the video_upload_id of uploaded video. After the video is uploaded, obtain the frame-by-frame results and select a specific frame as the video cover.
	// Path: /api/v2/video/get_cover_list
	// https://open.shopee.com/documents/v2/v2.video.get_cover_list?module=129&type=1
	GetCoverList(ctx context.Context, sid uint64, mid uint64, tok string, opt GetCoverListRequest) (*GetCoverListResponse, error)
	// GetEligibleVideoList {"content":"<p>Returns the authorized user’s published Shopee Videos that are eligible for cross-posting to Meta, newest first. Eligibility data is delayed by at least one day. Use the cursor to retrieve the next page. The response does not include a total count.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Returns the authorized user’s published Shopee Videos that are eligible for cross-posting to Meta, newest first. Eligibility data is delayed by at least one day. Use the cursor to retrieve the next page. The response does not include a total count."}]}]}
	// Path: /api/v2/video/get_eligible_video_list
	// https://open.shopee.com/documents/v2/v2.video.get_eligible_video_list?module=129&type=1
	GetEligibleVideoList(ctx context.Context, sid uint64, mid uint64, tok string, opt GetEligibleVideoListRequest) (*GetEligibleVideoListResponse, error)
	// GetMetricTrend Query video data indicator trends.
	// Path: /api/v2/video/get_metric_trend
	// https://open.shopee.com/documents/v2/v2.video.get_metric_trend?module=129&type=1
	GetMetricTrend(ctx context.Context, sid uint64, mid uint64, tok string, opt GetMetricTrendRequest) (*GetMetricTrendResponse, error)
	// GetOverviewPerformance {"content":"<p>Get overall performance data for all post Shopee Video. There is at least a one-day delay.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Get overall performance data for all post Shopee Video. There is at least a one-day delay."}]}]}
	// Path: /api/v2/video/get_overview_performance
	// https://open.shopee.com/documents/v2/v2.video.get_overview_performance?module=129&type=1
	GetOverviewPerformance(ctx context.Context, sid uint64, mid uint64, tok string, opt GetOverviewPerformanceRequest) (*GetOverviewPerformanceResponse, error)
	// GetProdcutPerformanceList {"content":"<p>Get specific performance data for products linked with Shopee Video. There is at least a one-day delay.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Get specific performance data for products linked with Shopee Video. There is at least a one-day delay."}]}]}
	// Path: /api/v2/video/get_prodcut_performance_list
	// https://open.shopee.com/documents/v2/v2.video.get_prodcut_performance_list?module=129&type=1
	GetProdcutPerformanceList(ctx context.Context, sid uint64, mid uint64, tok string, opt GetProdcutPerformanceListRequest) (*GetProdcutPerformanceListResponse, error)
	// GetProductPageVideoEligibility {"content":"<p>Check whether the authorized shop can remove an affiliate video from its product detail pages (PDPs) or undo a removal. This check does not change the video's status. A successful check can return is_eligible=false. See reason_code and reason_message for details.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Check whether the authorized shop can remove an affiliate video from its product detail pages (PDPs) or undo a removal. This check does not change the video's status. A successful check can return is_eligible=false. See reason_code and reason_message for details."}]}]}
	// Path: /api/v2/video/get_product_page_video_eligibility
	// https://open.shopee.com/documents/v2/v2.video.get_product_page_video_eligibility?module=129&type=1
	GetProductPageVideoEligibility(ctx context.Context, sid uint64, mid uint64, tok string, opt GetProductPageVideoEligibilityRequest) (*GetProductPageVideoEligibilityResponse, error)
	// GetUserDemographics Get user demographics data to better understand the types of viewers that watch your Shopee Video.
	// Path: /api/v2/video/get_user_demographics
	// https://open.shopee.com/documents/v2/v2.video.get_user_demographics?module=129&type=1
	GetUserDemographics(ctx context.Context, sid uint64, mid uint64, tok string) (*GetUserDemographicsResponse, error)
	// GetVideoDetail {"content":"<p>Get the detail information of video.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Get the detail information of video."}]}]}
	// Path: /api/v2/video/get_video_detail
	// https://open.shopee.com/documents/v2/v2.video.get_video_detail?module=129&type=1
	GetVideoDetail(ctx context.Context, sid uint64, mid uint64, tok string, opt GetVideoDetailRequest) (*GetVideoDetailResponse, error)
	// GetVideoDetailAudienceDistribution Get detailed audience distribution data for individual post Shopee Video. There is at least a one-day delay.
	// Path: /api/v2/video/get_video_detail_audience_distribution
	// https://open.shopee.com/documents/v2/v2.video.get_video_detail_audience_distribution?module=129&type=1
	GetVideoDetailAudienceDistribution(ctx context.Context, sid uint64, mid uint64, tok string, opt GetVideoDetailAudienceDistributionRequest) (*GetVideoDetailAudienceDistributionResponse, error)
	// GetVideoDetailMetricTrend Get detailed metric trend data for individual post Shopee Video. There is at least a one-day delay.
	// Path: /api/v2/video/get_video_detail_metric_trend
	// https://open.shopee.com/documents/v2/v2.video.get_video_detail_metric_trend?module=129&type=1
	GetVideoDetailMetricTrend(ctx context.Context, sid uint64, mid uint64, tok string, opt GetVideoDetailMetricTrendRequest) (*GetVideoDetailMetricTrendResponse, error)
	// GetVideoDetailPerformance {"content":"<p>Get detailed performance data for individual post Shopee Video. There is at least a one-day delay.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Get detailed performance data for individual post Shopee Video. There is at least a one-day delay."}]}]}
	// Path: /api/v2/video/get_video_detail_performance
	// https://open.shopee.com/documents/v2/v2.video.get_video_detail_performance?module=129&type=1
	GetVideoDetailPerformance(ctx context.Context, sid uint64, mid uint64, tok string, opt GetVideoDetailPerformanceRequest) (*GetVideoDetailPerformanceResponse, error)
	// GetVideoDetailProductPerformance Get performance data for products linked with individual post Shopee Video. There is at least a one-day delay.
	// Path: /api/v2/video/get_video_detail_product_performance
	// https://open.shopee.com/documents/v2/v2.video.get_video_detail_product_performance?module=129&type=1
	GetVideoDetailProductPerformance(ctx context.Context, sid uint64, mid uint64, tok string, opt GetVideoDetailProductPerformanceRequest) (*GetVideoDetailProductPerformanceResponse, error)
	// GetVideoList {"content":"<p>Get the list of video in draft status or video already post to Shopee Video.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Get the list of video in draft status or video already post to Shopee Video."}]}]}
	// Path: /api/v2/video/get_video_list
	// https://open.shopee.com/documents/v2/v2.video.get_video_list?module=129&type=1
	GetVideoList(ctx context.Context, sid uint64, mid uint64, tok string, opt GetVideoListRequest) (*GetVideoListResponse, error)
	// GetVideoPerformanceList {"content":"<p>Get specific performance data for individual post Shopee Video. There is at least a one-day delay.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Get specific performance data for individual post Shopee Video. There is at least a one-day delay."}]}]}
	// Path: /api/v2/video/get_video_performance_list
	// https://open.shopee.com/documents/v2/v2.video.get_video_performance_list?module=129&type=1
	GetVideoPerformanceList(ctx context.Context, sid uint64, mid uint64, tok string, opt GetVideoPerformanceListRequest) (*GetVideoPerformanceListResponse, error)
	// PostVideo You need to call v2.media.init_video_upload, v2.media.upload_video_part, and v2.media.complete_video_upload to upload the video, then call the v2.video.edit_video_info API to set video post information, finally call this API to post the video to Shopee Video.
	// Path: /api/v2/video/post_video
	// https://open.shopee.com/documents/v2/v2.video.post_video?module=129&type=1
	PostVideo(ctx context.Context, sid uint64, mid uint64, tok string, req PostVideoRequest) (*PostVideoResponse, error)
	// UpdateProductPageVideoEligibility {"content":"<p>Remove an affiliate video from this shop's product detail pages (PDPs) or undo its removal. The change applies to all current and future product links in this shop. Other shops are unaffected. Undoing removal does not guarantee placement. Pass shop_id in the URL query. Send only post_id and action in a single application/json object of at most 16 KiB.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Remove an affiliate video from this shop's product detail pages (PDPs) or undo its removal. The change applies to all current and future product links in this shop. Other shops are unaffected. Undoing removal does not guarantee placement. Pass shop_id in the URL query. Send only post_id and action in a single application/json object of at most 16 KiB."}]}]}
	// Path: /api/v2/video/update_product_page_video_eligibility
	// https://open.shopee.com/documents/v2/v2.video.update_product_page_video_eligibility?module=129&type=1
	UpdateProductPageVideoEligibility(ctx context.Context, sid uint64, mid uint64, tok string, req UpdateProductPageVideoEligibilityRequest) (*UpdateProductPageVideoEligibilityResponse, error)
}

type VideoServiceOp[T any] struct {
	client *Client[T]
}

// DeleteVideo Use this API to delete video. You can delete the video for both draft and post status.
// Path: /api/v2/video/delete_video
// https://open.shopee.com/documents/v2/v2.video.delete_video?module=129&type=1
func (s *VideoServiceOp[T]) DeleteVideo(ctx context.Context, sid uint64, mid uint64, tok string, req DeleteVideoRequest) (*DeleteVideoResponse, error) {
	path := "/video/delete_video"
	resp := new(DeleteVideoResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// EditVideoInfo {"content":"<p>You need to call v2.media.init_video_upload, v2.media.upload_video_part, and v2.media.complete_video_upload to upload the video, and call the v2.media.get_video_upload_result to get the video_upload_id of uploaded video first, then call this API to set video post information. After submit, the video is still draft status, you need to call v2.video.post_video to post the video to Shopee Video. You can only set and update post information before the video is post.</p>","raw_content":[{"name":"paragraph","children":[{"data":"You need to call v2.media.init_video_upload, v2.media.upload_video_part, and v2.media.complete_video_upload to upload the video, and call the v2.media.get_video_upload_result to get the video_upload_id of uploaded video first, then call this API to set video post information. After submit, the video is still draft status, you need to call v2.video.post_video to post the video to Shopee Video. You can only set and update post information before the video is post."}]}]}
// Path: /api/v2/video/edit_video_info
// https://open.shopee.com/documents/v2/v2.video.edit_video_info?module=129&type=1
func (s *VideoServiceOp[T]) EditVideoInfo(ctx context.Context, sid uint64, mid uint64, tok string, req EditVideoInfoRequest) (*EditVideoInfoResponse, error) {
	path := "/video/edit_video_info"
	resp := new(EditVideoInfoResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// GetAffiliatePdpVideoList {"content":"<p>List affiliate videos linked to this shop's products that are candidates for product detail pages (PDPs) or have been removed by the shop. Candidate data comes from the previous day's snapshot. Use get_product_page_video_eligibility to check the current status before taking action.</p>","raw_content":[{"name":"paragraph","children":[{"data":"List affiliate videos linked to this shop's products that are candidates for product detail pages (PDPs) or have been removed by the shop. Candidate data comes from the previous day's snapshot. Use get_product_page_video_eligibility to check the current status before taking action."}]}]}
// Path: /api/v2/video/get_affiliate_pdp_video_list
// https://open.shopee.com/documents/v2/v2.video.get_affiliate_pdp_video_list?module=129&type=1
func (s *VideoServiceOp[T]) GetAffiliatePdpVideoList(ctx context.Context, sid uint64, mid uint64, tok string, opt GetAffiliatePdpVideoListRequest) (*GetAffiliatePdpVideoListResponse, error) {
	path := "/video/get_affiliate_pdp_video_list"
	resp := new(GetAffiliatePdpVideoListResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetCoverList You need to call v2.media.init_video_upload, v2.media.upload_video_part, and v2.media.complete_video_upload to upload the video, and call the v2.media.get_video_upload_result to get the video_upload_id of uploaded video. After the video is uploaded, obtain the frame-by-frame results and select a specific frame as the video cover.
// Path: /api/v2/video/get_cover_list
// https://open.shopee.com/documents/v2/v2.video.get_cover_list?module=129&type=1
func (s *VideoServiceOp[T]) GetCoverList(ctx context.Context, sid uint64, mid uint64, tok string, opt GetCoverListRequest) (*GetCoverListResponse, error) {
	path := "/video/get_cover_list"
	resp := new(GetCoverListResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetEligibleVideoList {"content":"<p>Returns the authorized user’s published Shopee Videos that are eligible for cross-posting to Meta, newest first. Eligibility data is delayed by at least one day. Use the cursor to retrieve the next page. The response does not include a total count.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Returns the authorized user’s published Shopee Videos that are eligible for cross-posting to Meta, newest first. Eligibility data is delayed by at least one day. Use the cursor to retrieve the next page. The response does not include a total count."}]}]}
// Path: /api/v2/video/get_eligible_video_list
// https://open.shopee.com/documents/v2/v2.video.get_eligible_video_list?module=129&type=1
func (s *VideoServiceOp[T]) GetEligibleVideoList(ctx context.Context, sid uint64, mid uint64, tok string, opt GetEligibleVideoListRequest) (*GetEligibleVideoListResponse, error) {
	path := "/video/get_eligible_video_list"
	resp := new(GetEligibleVideoListResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetMetricTrend Query video data indicator trends.
// Path: /api/v2/video/get_metric_trend
// https://open.shopee.com/documents/v2/v2.video.get_metric_trend?module=129&type=1
func (s *VideoServiceOp[T]) GetMetricTrend(ctx context.Context, sid uint64, mid uint64, tok string, opt GetMetricTrendRequest) (*GetMetricTrendResponse, error) {
	path := "/video/get_metric_trend"
	resp := new(GetMetricTrendResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetOverviewPerformance {"content":"<p>Get overall performance data for all post Shopee Video. There is at least a one-day delay.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Get overall performance data for all post Shopee Video. There is at least a one-day delay."}]}]}
// Path: /api/v2/video/get_overview_performance
// https://open.shopee.com/documents/v2/v2.video.get_overview_performance?module=129&type=1
func (s *VideoServiceOp[T]) GetOverviewPerformance(ctx context.Context, sid uint64, mid uint64, tok string, opt GetOverviewPerformanceRequest) (*GetOverviewPerformanceResponse, error) {
	path := "/video/get_overview_performance"
	resp := new(GetOverviewPerformanceResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetProdcutPerformanceList {"content":"<p>Get specific performance data for products linked with Shopee Video. There is at least a one-day delay.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Get specific performance data for products linked with Shopee Video. There is at least a one-day delay."}]}]}
// Path: /api/v2/video/get_prodcut_performance_list
// https://open.shopee.com/documents/v2/v2.video.get_prodcut_performance_list?module=129&type=1
func (s *VideoServiceOp[T]) GetProdcutPerformanceList(ctx context.Context, sid uint64, mid uint64, tok string, opt GetProdcutPerformanceListRequest) (*GetProdcutPerformanceListResponse, error) {
	path := "/video/get_prodcut_performance_list"
	resp := new(GetProdcutPerformanceListResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetProductPageVideoEligibility {"content":"<p>Check whether the authorized shop can remove an affiliate video from its product detail pages (PDPs) or undo a removal. This check does not change the video's status. A successful check can return is_eligible=false. See reason_code and reason_message for details.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Check whether the authorized shop can remove an affiliate video from its product detail pages (PDPs) or undo a removal. This check does not change the video's status. A successful check can return is_eligible=false. See reason_code and reason_message for details."}]}]}
// Path: /api/v2/video/get_product_page_video_eligibility
// https://open.shopee.com/documents/v2/v2.video.get_product_page_video_eligibility?module=129&type=1
func (s *VideoServiceOp[T]) GetProductPageVideoEligibility(ctx context.Context, sid uint64, mid uint64, tok string, opt GetProductPageVideoEligibilityRequest) (*GetProductPageVideoEligibilityResponse, error) {
	path := "/video/get_product_page_video_eligibility"
	resp := new(GetProductPageVideoEligibilityResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetUserDemographics Get user demographics data to better understand the types of viewers that watch your Shopee Video.
// Path: /api/v2/video/get_user_demographics
// https://open.shopee.com/documents/v2/v2.video.get_user_demographics?module=129&type=1
func (s *VideoServiceOp[T]) GetUserDemographics(ctx context.Context, sid uint64, mid uint64, tok string) (*GetUserDemographicsResponse, error) {
	path := "/video/get_user_demographics"
	resp := new(GetUserDemographicsResponse)
	err := s.client.Get(ctx, path, resp, nil, sid, mid, tok)
	return resp, err
}

// GetVideoDetail {"content":"<p>Get the detail information of video.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Get the detail information of video."}]}]}
// Path: /api/v2/video/get_video_detail
// https://open.shopee.com/documents/v2/v2.video.get_video_detail?module=129&type=1
func (s *VideoServiceOp[T]) GetVideoDetail(ctx context.Context, sid uint64, mid uint64, tok string, opt GetVideoDetailRequest) (*GetVideoDetailResponse, error) {
	path := "/video/get_video_detail"
	resp := new(GetVideoDetailResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetVideoDetailAudienceDistribution Get detailed audience distribution data for individual post Shopee Video. There is at least a one-day delay.
// Path: /api/v2/video/get_video_detail_audience_distribution
// https://open.shopee.com/documents/v2/v2.video.get_video_detail_audience_distribution?module=129&type=1
func (s *VideoServiceOp[T]) GetVideoDetailAudienceDistribution(ctx context.Context, sid uint64, mid uint64, tok string, opt GetVideoDetailAudienceDistributionRequest) (*GetVideoDetailAudienceDistributionResponse, error) {
	path := "/video/get_video_detail_audience_distribution"
	resp := new(GetVideoDetailAudienceDistributionResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetVideoDetailMetricTrend Get detailed metric trend data for individual post Shopee Video. There is at least a one-day delay.
// Path: /api/v2/video/get_video_detail_metric_trend
// https://open.shopee.com/documents/v2/v2.video.get_video_detail_metric_trend?module=129&type=1
func (s *VideoServiceOp[T]) GetVideoDetailMetricTrend(ctx context.Context, sid uint64, mid uint64, tok string, opt GetVideoDetailMetricTrendRequest) (*GetVideoDetailMetricTrendResponse, error) {
	path := "/video/get_video_detail_metric_trend"
	resp := new(GetVideoDetailMetricTrendResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetVideoDetailPerformance {"content":"<p>Get detailed performance data for individual post Shopee Video. There is at least a one-day delay.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Get detailed performance data for individual post Shopee Video. There is at least a one-day delay."}]}]}
// Path: /api/v2/video/get_video_detail_performance
// https://open.shopee.com/documents/v2/v2.video.get_video_detail_performance?module=129&type=1
func (s *VideoServiceOp[T]) GetVideoDetailPerformance(ctx context.Context, sid uint64, mid uint64, tok string, opt GetVideoDetailPerformanceRequest) (*GetVideoDetailPerformanceResponse, error) {
	path := "/video/get_video_detail_performance"
	resp := new(GetVideoDetailPerformanceResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetVideoDetailProductPerformance Get performance data for products linked with individual post Shopee Video. There is at least a one-day delay.
// Path: /api/v2/video/get_video_detail_product_performance
// https://open.shopee.com/documents/v2/v2.video.get_video_detail_product_performance?module=129&type=1
func (s *VideoServiceOp[T]) GetVideoDetailProductPerformance(ctx context.Context, sid uint64, mid uint64, tok string, opt GetVideoDetailProductPerformanceRequest) (*GetVideoDetailProductPerformanceResponse, error) {
	path := "/video/get_video_detail_product_performance"
	resp := new(GetVideoDetailProductPerformanceResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetVideoList {"content":"<p>Get the list of video in draft status or video already post to Shopee Video.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Get the list of video in draft status or video already post to Shopee Video."}]}]}
// Path: /api/v2/video/get_video_list
// https://open.shopee.com/documents/v2/v2.video.get_video_list?module=129&type=1
func (s *VideoServiceOp[T]) GetVideoList(ctx context.Context, sid uint64, mid uint64, tok string, opt GetVideoListRequest) (*GetVideoListResponse, error) {
	path := "/video/get_video_list"
	resp := new(GetVideoListResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// GetVideoPerformanceList {"content":"<p>Get specific performance data for individual post Shopee Video. There is at least a one-day delay.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Get specific performance data for individual post Shopee Video. There is at least a one-day delay."}]}]}
// Path: /api/v2/video/get_video_performance_list
// https://open.shopee.com/documents/v2/v2.video.get_video_performance_list?module=129&type=1
func (s *VideoServiceOp[T]) GetVideoPerformanceList(ctx context.Context, sid uint64, mid uint64, tok string, opt GetVideoPerformanceListRequest) (*GetVideoPerformanceListResponse, error) {
	path := "/video/get_video_performance_list"
	resp := new(GetVideoPerformanceListResponse)
	err := s.client.Get(ctx, path, resp, opt, sid, mid, tok)
	return resp, err
}

// PostVideo You need to call v2.media.init_video_upload, v2.media.upload_video_part, and v2.media.complete_video_upload to upload the video, then call the v2.video.edit_video_info API to set video post information, finally call this API to post the video to Shopee Video.
// Path: /api/v2/video/post_video
// https://open.shopee.com/documents/v2/v2.video.post_video?module=129&type=1
func (s *VideoServiceOp[T]) PostVideo(ctx context.Context, sid uint64, mid uint64, tok string, req PostVideoRequest) (*PostVideoResponse, error) {
	path := "/video/post_video"
	resp := new(PostVideoResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}

// UpdateProductPageVideoEligibility {"content":"<p>Remove an affiliate video from this shop's product detail pages (PDPs) or undo its removal. The change applies to all current and future product links in this shop. Other shops are unaffected. Undoing removal does not guarantee placement. Pass shop_id in the URL query. Send only post_id and action in a single application/json object of at most 16 KiB.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Remove an affiliate video from this shop's product detail pages (PDPs) or undo its removal. The change applies to all current and future product links in this shop. Other shops are unaffected. Undoing removal does not guarantee placement. Pass shop_id in the URL query. Send only post_id and action in a single application/json object of at most 16 KiB."}]}]}
// Path: /api/v2/video/update_product_page_video_eligibility
// https://open.shopee.com/documents/v2/v2.video.update_product_page_video_eligibility?module=129&type=1
func (s *VideoServiceOp[T]) UpdateProductPageVideoEligibility(ctx context.Context, sid uint64, mid uint64, tok string, req UpdateProductPageVideoEligibilityRequest) (*UpdateProductPageVideoEligibilityResponse, error) {
	path := "/video/update_product_page_video_eligibility"
	resp := new(UpdateProductPageVideoEligibilityResponse)
	err := s.client.Post(ctx, path, req, resp, sid, mid, tok)
	return resp, err
}
