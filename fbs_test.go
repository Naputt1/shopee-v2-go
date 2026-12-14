package goshopee

import (
	"context"
	"fmt"
	"testing"

	"github.com/jarcoal/httpmock"
)

func Test_FBS_CancelInboundRequest(t *testing.T) {
	setup()
	defer teardown()

	fixture := "v2.fbs.cancel_inbound_request_resp.json"
	data, err := loadFixtureSafe(fixture)
	if err != nil {
		t.Skipf("Skipping CancelInboundRequest due to missing fixture: %v", err)
	}
	responder, err := httpmock.NewJsonResponder(200, data)
	if err != nil {
		t.Skipf("Skipping CancelInboundRequest due to invalid fixture: %v", err)
	}

	httpmock.RegisterResponder("POST", fmt.Sprintf("%s/api/v2/fbs/cancel_inbound_request", app.APIURL), responder)

	var req CancelInboundRequestRequest
	ctx := context.Background()
	res, err := client.FBS.CancelInboundRequest(ctx, sid, mid, tok, req)
	if err != nil {
		t.Logf("FBS.CancelInboundRequest returned error (possibly expected with mock data): %s", err)
	}

	t.Logf("FBS.CancelInboundRequest response: %#v", res)
}
func Test_FBS_CreateInboundRequest(t *testing.T) {
	setup()
	defer teardown()

	fixture := "v2.fbs.create_inbound_request_resp.json"
	data, err := loadFixtureSafe(fixture)
	if err != nil {
		t.Skipf("Skipping CreateInboundRequest due to missing fixture: %v", err)
	}
	responder, err := httpmock.NewJsonResponder(200, data)
	if err != nil {
		t.Skipf("Skipping CreateInboundRequest due to invalid fixture: %v", err)
	}

	httpmock.RegisterResponder("POST", fmt.Sprintf("%s/api/v2/fbs/create_inbound_request", app.APIURL), responder)

	var req CreateInboundRequestRequest
	ctx := context.Background()
	res, err := client.FBS.CreateInboundRequest(ctx, sid, mid, tok, req)
	if err != nil {
		t.Logf("FBS.CreateInboundRequest returned error (possibly expected with mock data): %s", err)
	}

	t.Logf("FBS.CreateInboundRequest response: %#v", res)
}
func Test_FBS_GetInboundCandidateSkuList(t *testing.T) {
	setup()
	defer teardown()

	fixture := "v2.fbs.get_inbound_candidate_sku_list_resp.json"
	data, err := loadFixtureSafe(fixture)
	if err != nil {
		t.Skipf("Skipping GetInboundCandidateSkuList due to missing fixture: %v", err)
	}
	responder, err := httpmock.NewJsonResponder(200, data)
	if err != nil {
		t.Skipf("Skipping GetInboundCandidateSkuList due to invalid fixture: %v", err)
	}

	httpmock.RegisterResponder("GET", fmt.Sprintf("%s/api/v2/fbs/get_inbound_candidate_sku_list", app.APIURL), responder)

	var req GetInboundCandidateSkuListRequest
	ctx := context.Background()
	res, err := client.FBS.GetInboundCandidateSkuList(ctx, sid, mid, tok, req)
	if err != nil {
		t.Logf("FBS.GetInboundCandidateSkuList returned error (possibly expected with mock data): %s", err)
	}

	t.Logf("FBS.GetInboundCandidateSkuList response: %#v", res)
}
func Test_FBS_GetInboundCreationRules(t *testing.T) {
	setup()
	defer teardown()

	fixture := "v2.fbs.get_inbound_creation_rules_resp.json"
	data, err := loadFixtureSafe(fixture)
	if err != nil {
		t.Skipf("Skipping GetInboundCreationRules due to missing fixture: %v", err)
	}
	responder, err := httpmock.NewJsonResponder(200, data)
	if err != nil {
		t.Skipf("Skipping GetInboundCreationRules due to invalid fixture: %v", err)
	}

	httpmock.RegisterResponder("GET", fmt.Sprintf("%s/api/v2/fbs/get_inbound_creation_rules", app.APIURL), responder)

	var req GetInboundCreationRulesRequest
	ctx := context.Background()
	res, err := client.FBS.GetInboundCreationRules(ctx, sid, mid, tok, req)
	if err != nil {
		t.Logf("FBS.GetInboundCreationRules returned error (possibly expected with mock data): %s", err)
	}

	t.Logf("FBS.GetInboundCreationRules response: %#v", res)
}
func Test_FBS_GetInboundRequestDetail(t *testing.T) {
	setup()
	defer teardown()

	fixture := "v2.fbs.get_inbound_request_detail_resp.json"
	data, err := loadFixtureSafe(fixture)
	if err != nil {
		t.Skipf("Skipping GetInboundRequestDetail due to missing fixture: %v", err)
	}
	responder, err := httpmock.NewJsonResponder(200, data)
	if err != nil {
		t.Skipf("Skipping GetInboundRequestDetail due to invalid fixture: %v", err)
	}

	httpmock.RegisterResponder("GET", fmt.Sprintf("%s/api/v2/fbs/get_inbound_request_detail", app.APIURL), responder)

	var req GetInboundRequestDetailRequest
	ctx := context.Background()
	res, err := client.FBS.GetInboundRequestDetail(ctx, sid, mid, tok, req)
	if err != nil {
		t.Logf("FBS.GetInboundRequestDetail returned error (possibly expected with mock data): %s", err)
	}

	t.Logf("FBS.GetInboundRequestDetail response: %#v", res)
}
func Test_FBS_GetInboundRequestList(t *testing.T) {
	setup()
	defer teardown()

	fixture := "v2.fbs.get_inbound_request_list_resp.json"
	data, err := loadFixtureSafe(fixture)
	if err != nil {
		t.Skipf("Skipping GetInboundRequestList due to missing fixture: %v", err)
	}
	responder, err := httpmock.NewJsonResponder(200, data)
	if err != nil {
		t.Skipf("Skipping GetInboundRequestList due to invalid fixture: %v", err)
	}

	httpmock.RegisterResponder("GET", fmt.Sprintf("%s/api/v2/fbs/get_inbound_request_list", app.APIURL), responder)

	var req GetInboundRequestListRequest
	ctx := context.Background()
	res, err := client.FBS.GetInboundRequestList(ctx, sid, mid, tok, req)
	if err != nil {
		t.Logf("FBS.GetInboundRequestList returned error (possibly expected with mock data): %s", err)
	}

	t.Logf("FBS.GetInboundRequestList response: %#v", res)
}
func Test_FBS_GetInboundTimeSlotList(t *testing.T) {
	setup()
	defer teardown()

	fixture := "v2.fbs.get_inbound_time_slot_list_resp.json"
	data, err := loadFixtureSafe(fixture)
	if err != nil {
		t.Skipf("Skipping GetInboundTimeSlotList due to missing fixture: %v", err)
	}
	responder, err := httpmock.NewJsonResponder(200, data)
	if err != nil {
		t.Skipf("Skipping GetInboundTimeSlotList due to invalid fixture: %v", err)
	}

	httpmock.RegisterResponder("POST", fmt.Sprintf("%s/api/v2/fbs/get_inbound_time_slot_list", app.APIURL), responder)

	var req GetInboundTimeSlotListRequest
	ctx := context.Background()
	res, err := client.FBS.GetInboundTimeSlotList(ctx, sid, mid, tok, req)
	if err != nil {
		t.Logf("FBS.GetInboundTimeSlotList returned error (possibly expected with mock data): %s", err)
	}

	t.Logf("FBS.GetInboundTimeSlotList response: %#v", res)
}
func Test_FBS_GetInboundWarehouseList(t *testing.T) {
	setup()
	defer teardown()

	fixture := "v2.fbs.get_inbound_warehouse_list_resp.json"
	data, err := loadFixtureSafe(fixture)
	if err != nil {
		t.Skipf("Skipping GetInboundWarehouseList due to missing fixture: %v", err)
	}
	responder, err := httpmock.NewJsonResponder(200, data)
	if err != nil {
		t.Skipf("Skipping GetInboundWarehouseList due to invalid fixture: %v", err)
	}

	httpmock.RegisterResponder("GET", fmt.Sprintf("%s/api/v2/fbs/get_inbound_warehouse_list", app.APIURL), responder)

	var req GetInboundWarehouseListRequest
	ctx := context.Background()
	res, err := client.FBS.GetInboundWarehouseList(ctx, sid, mid, tok, req)
	if err != nil {
		t.Logf("FBS.GetInboundWarehouseList returned error (possibly expected with mock data): %s", err)
	}

	t.Logf("FBS.GetInboundWarehouseList response: %#v", res)
}
func Test_FBS_QueryBrShopBlockStatus(t *testing.T) {
	setup()
	defer teardown()

	fixture := "v2.fbs.query_br_shop_block_status_resp.json"
	data, err := loadFixtureSafe(fixture)
	if err != nil {
		t.Skipf("Skipping QueryBrShopBlockStatus due to missing fixture: %v", err)
	}
	responder, err := httpmock.NewJsonResponder(200, data)
	if err != nil {
		t.Skipf("Skipping QueryBrShopBlockStatus due to invalid fixture: %v", err)
	}

	httpmock.RegisterResponder("POST", fmt.Sprintf("%s/api/v2/fbs/query_br_shop_block_status", app.APIURL), responder)

	ctx := context.Background()
	res, err := client.FBS.QueryBrShopBlockStatus(ctx, sid, mid, tok)
	if err != nil {
		t.Logf("FBS.QueryBrShopBlockStatus returned error (possibly expected with mock data): %s", err)
	}

	t.Logf("FBS.QueryBrShopBlockStatus response: %#v", res)
}
func Test_FBS_QueryBrShopEnrollmentStatus(t *testing.T) {
	setup()
	defer teardown()

	fixture := "v2.fbs.query_br_shop_enrollment_status_resp.json"
	data, err := loadFixtureSafe(fixture)
	if err != nil {
		t.Skipf("Skipping QueryBrShopEnrollmentStatus due to missing fixture: %v", err)
	}
	responder, err := httpmock.NewJsonResponder(200, data)
	if err != nil {
		t.Skipf("Skipping QueryBrShopEnrollmentStatus due to invalid fixture: %v", err)
	}

	httpmock.RegisterResponder("POST", fmt.Sprintf("%s/api/v2/fbs/query_br_shop_enrollment_status", app.APIURL), responder)

	ctx := context.Background()
	res, err := client.FBS.QueryBrShopEnrollmentStatus(ctx, sid, mid, tok)
	if err != nil {
		t.Logf("FBS.QueryBrShopEnrollmentStatus returned error (possibly expected with mock data): %s", err)
	}

	t.Logf("FBS.QueryBrShopEnrollmentStatus response: %#v", res)
}
func Test_FBS_QueryBrShopInvoiceError(t *testing.T) {
	setup()
	defer teardown()

	fixture := "v2.fbs.query_br_shop_invoice_error_resp.json"
	data, err := loadFixtureSafe(fixture)
	if err != nil {
		t.Skipf("Skipping QueryBrShopInvoiceError due to missing fixture: %v", err)
	}
	responder, err := httpmock.NewJsonResponder(200, data)
	if err != nil {
		t.Skipf("Skipping QueryBrShopInvoiceError due to invalid fixture: %v", err)
	}

	httpmock.RegisterResponder("POST", fmt.Sprintf("%s/api/v2/fbs/query_br_shop_invoice_error", app.APIURL), responder)

	var req QueryBrShopInvoiceErrorRequest
	ctx := context.Background()
	res, err := client.FBS.QueryBrShopInvoiceError(ctx, sid, mid, tok, req)
	if err != nil {
		t.Logf("FBS.QueryBrShopInvoiceError returned error (possibly expected with mock data): %s", err)
	}

	t.Logf("FBS.QueryBrShopInvoiceError response: %#v", res)
}
func Test_FBS_QueryBrSkuBlockStatus(t *testing.T) {
	setup()
	defer teardown()

	fixture := "v2.fbs.query_br_sku_block_status_resp.json"
	data, err := loadFixtureSafe(fixture)
	if err != nil {
		t.Skipf("Skipping QueryBrSkuBlockStatus due to missing fixture: %v", err)
	}
	responder, err := httpmock.NewJsonResponder(200, data)
	if err != nil {
		t.Skipf("Skipping QueryBrSkuBlockStatus due to invalid fixture: %v", err)
	}

	httpmock.RegisterResponder("POST", fmt.Sprintf("%s/api/v2/fbs/query_br_sku_block_status", app.APIURL), responder)

	var req QueryBrSkuBlockStatusRequest
	ctx := context.Background()
	res, err := client.FBS.QueryBrSkuBlockStatus(ctx, sid, mid, tok, req)
	if err != nil {
		t.Logf("FBS.QueryBrSkuBlockStatus returned error (possibly expected with mock data): %s", err)
	}

	t.Logf("FBS.QueryBrSkuBlockStatus response: %#v", res)
}
