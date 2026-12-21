package goshopee

import (
	"context"
	"io"
)

type MediaSpaceService interface {
	// CancelVideoUpload Cancel a video upload session
	// Path: /api/v2/media_space/cancel_video_upload
	// https://open.shopee.com/documents/v2/v2.media_space.cancel_video_upload?module=91&type=1
	CancelVideoUpload(ctx context.Context, sid uint64, mid uint64, tok string, filename string) (*MediaSpaceCancelVideoUploadResponse, error)
	CancelVideoUploadFromReader(ctx context.Context, sid uint64, mid uint64, tok string, filename string, reader io.Reader) (*MediaSpaceCancelVideoUploadResponse, error)
	// CompleteVideoUpload {"content":"<p>Complete the video upload and starts the transcoding process when all parts are uploaded successfully.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Complete the video upload and starts the transcoding process when all parts are uploaded successfully."}]}]}
	// Path: /api/v2/media_space/complete_video_upload
	// https://open.shopee.com/documents/v2/v2.media_space.complete_video_upload?module=91&type=1
	CompleteVideoUpload(ctx context.Context, sid uint64, mid uint64, tok string, filename string) (*MediaSpaceCompleteVideoUploadResponse, error)
	CompleteVideoUploadFromReader(ctx context.Context, sid uint64, mid uint64, tok string, filename string, reader io.Reader) (*MediaSpaceCompleteVideoUploadResponse, error)
	// GetVideoUploadResult {"content":"<p>Query the upload status and result of video upload.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Query the upload status and result of video upload."}]}]}
	// Path: /api/v2/media_space/get_video_upload_result
	// https://open.shopee.com/documents/v2/v2.media_space.get_video_upload_result?module=91&type=1
	GetVideoUploadResult(ctx context.Context, sid uint64, mid uint64, tok string, filename string) (*MediaSpaceGetVideoUploadResultResponse, error)
	GetVideoUploadResultFromReader(ctx context.Context, sid uint64, mid uint64, tok string, filename string, reader io.Reader) (*MediaSpaceGetVideoUploadResultResponse, error)
	// InitVideoUpload {"content":"<p>Initiate video upload session.<br><br>Video duration should be between 10s and 60s (inclusive).</p>","raw_content":[{"name":"paragraph","children":[{"data":"Initiate video upload session."},{"name":"softBreak"},{"name":"softBreak"},{"data":"Video duration should be between 10s and 60s (inclusive)."}]}]}
	// Path: /api/v2/media_space/init_video_upload
	// https://open.shopee.com/documents/v2/v2.media_space.init_video_upload?module=91&type=1
	InitVideoUpload(ctx context.Context, sid uint64, mid uint64, tok string, filename string) (*MediaSpaceInitVideoUploadResponse, error)
	InitVideoUploadFromReader(ctx context.Context, sid uint64, mid uint64, tok string, filename string, reader io.Reader) (*MediaSpaceInitVideoUploadResponse, error)
	// UploadImage {"content":"<p>Use this API to upload multiple image files (less than 9 images).</p>","raw_content":[{"name":"paragraph","children":[{"data":"Use this API to upload multiple image files (less than 9 images)."}]}]}
	// Path: /api/v2/media_space/upload_image
	// https://open.shopee.com/documents/v2/v2.media_space.upload_image?module=91&type=1
	UploadImage(ctx context.Context, sid uint64, mid uint64, tok string, filename string) (*MediaSpaceUploadImageResponse, error)
	UploadImageFromReader(ctx context.Context, sid uint64, mid uint64, tok string, filename string, reader io.Reader) (*MediaSpaceUploadImageResponse, error)
	// UploadVideoPart {"content":"<p>Upload video file by part using the upload_id in initiate_video_upload.<br><br>The request Content-Type of this API should be of multipart/form-data<br><br>&nbsp;</p>","raw_content":[{"name":"paragraph","children":[{"data":"Upload video file by part using the upload_id in initiate_video_upload."},{"name":"softBreak"},{"name":"softBreak"},{"data":"The request Content-Type of this API should be of multipart/form-data"},{"name":"softBreak"},{"name":"softBreak"},{"data":" "}]}]}
	// Path: /api/v2/media_space/upload_video_part
	// https://open.shopee.com/documents/v2/v2.media_space.upload_video_part?module=91&type=1
	UploadVideoPart(ctx context.Context, sid uint64, mid uint64, tok string, filename string) (*MediaSpaceUploadVideoPartResponse, error)
	UploadVideoPartFromReader(ctx context.Context, sid uint64, mid uint64, tok string, filename string, reader io.Reader) (*MediaSpaceUploadVideoPartResponse, error)
}

type MediaSpaceServiceOp[T any] struct {
	client *Client[T]
}

// CancelVideoUpload Cancel a video upload session
// Path: /api/v2/media_space/cancel_video_upload
// https://open.shopee.com/documents/v2/v2.media_space.cancel_video_upload?module=91&type=1
func (s *MediaSpaceServiceOp[T]) CancelVideoUpload(ctx context.Context, sid uint64, mid uint64, tok string, filename string) (*MediaSpaceCancelVideoUploadResponse, error) {
	path := "/media_space/cancel_video_upload"
	resp := new(MediaSpaceCancelVideoUploadResponse)
	err := s.client.Upload(ctx, path, "image", filename, resp, sid, mid, tok)
	return resp, err
}

func (s *MediaSpaceServiceOp[T]) CancelVideoUploadFromReader(ctx context.Context, sid uint64, mid uint64, tok string, filename string, reader io.Reader) (*MediaSpaceCancelVideoUploadResponse, error) {
	path := "/media_space/cancel_video_upload"
	resp := new(MediaSpaceCancelVideoUploadResponse)
	err := s.client.UploadFromReader(ctx, path, "image", filename, reader, resp, sid, mid, tok)
	return resp, err
}

// CompleteVideoUpload {"content":"<p>Complete the video upload and starts the transcoding process when all parts are uploaded successfully.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Complete the video upload and starts the transcoding process when all parts are uploaded successfully."}]}]}
// Path: /api/v2/media_space/complete_video_upload
// https://open.shopee.com/documents/v2/v2.media_space.complete_video_upload?module=91&type=1
func (s *MediaSpaceServiceOp[T]) CompleteVideoUpload(ctx context.Context, sid uint64, mid uint64, tok string, filename string) (*MediaSpaceCompleteVideoUploadResponse, error) {
	path := "/media_space/complete_video_upload"
	resp := new(MediaSpaceCompleteVideoUploadResponse)
	err := s.client.Upload(ctx, path, "image", filename, resp, sid, mid, tok)
	return resp, err
}

func (s *MediaSpaceServiceOp[T]) CompleteVideoUploadFromReader(ctx context.Context, sid uint64, mid uint64, tok string, filename string, reader io.Reader) (*MediaSpaceCompleteVideoUploadResponse, error) {
	path := "/media_space/complete_video_upload"
	resp := new(MediaSpaceCompleteVideoUploadResponse)
	err := s.client.UploadFromReader(ctx, path, "image", filename, reader, resp, sid, mid, tok)
	return resp, err
}

// GetVideoUploadResult {"content":"<p>Query the upload status and result of video upload.</p>","raw_content":[{"name":"paragraph","children":[{"data":"Query the upload status and result of video upload."}]}]}
// Path: /api/v2/media_space/get_video_upload_result
// https://open.shopee.com/documents/v2/v2.media_space.get_video_upload_result?module=91&type=1
func (s *MediaSpaceServiceOp[T]) GetVideoUploadResult(ctx context.Context, sid uint64, mid uint64, tok string, filename string) (*MediaSpaceGetVideoUploadResultResponse, error) {
	path := "/media_space/get_video_upload_result"
	resp := new(MediaSpaceGetVideoUploadResultResponse)
	err := s.client.Upload(ctx, path, "image", filename, resp, sid, mid, tok)
	return resp, err
}

func (s *MediaSpaceServiceOp[T]) GetVideoUploadResultFromReader(ctx context.Context, sid uint64, mid uint64, tok string, filename string, reader io.Reader) (*MediaSpaceGetVideoUploadResultResponse, error) {
	path := "/media_space/get_video_upload_result"
	resp := new(MediaSpaceGetVideoUploadResultResponse)
	err := s.client.UploadFromReader(ctx, path, "image", filename, reader, resp, sid, mid, tok)
	return resp, err
}

// InitVideoUpload {"content":"<p>Initiate video upload session.<br><br>Video duration should be between 10s and 60s (inclusive).</p>","raw_content":[{"name":"paragraph","children":[{"data":"Initiate video upload session."},{"name":"softBreak"},{"name":"softBreak"},{"data":"Video duration should be between 10s and 60s (inclusive)."}]}]}
// Path: /api/v2/media_space/init_video_upload
// https://open.shopee.com/documents/v2/v2.media_space.init_video_upload?module=91&type=1
func (s *MediaSpaceServiceOp[T]) InitVideoUpload(ctx context.Context, sid uint64, mid uint64, tok string, filename string) (*MediaSpaceInitVideoUploadResponse, error) {
	path := "/media_space/init_video_upload"
	resp := new(MediaSpaceInitVideoUploadResponse)
	err := s.client.Upload(ctx, path, "image", filename, resp, sid, mid, tok)
	return resp, err
}

func (s *MediaSpaceServiceOp[T]) InitVideoUploadFromReader(ctx context.Context, sid uint64, mid uint64, tok string, filename string, reader io.Reader) (*MediaSpaceInitVideoUploadResponse, error) {
	path := "/media_space/init_video_upload"
	resp := new(MediaSpaceInitVideoUploadResponse)
	err := s.client.UploadFromReader(ctx, path, "image", filename, reader, resp, sid, mid, tok)
	return resp, err
}

// UploadImage {"content":"<p>Use this API to upload multiple image files (less than 9 images).</p>","raw_content":[{"name":"paragraph","children":[{"data":"Use this API to upload multiple image files (less than 9 images)."}]}]}
// Path: /api/v2/media_space/upload_image
// https://open.shopee.com/documents/v2/v2.media_space.upload_image?module=91&type=1
func (s *MediaSpaceServiceOp[T]) UploadImage(ctx context.Context, sid uint64, mid uint64, tok string, filename string) (*MediaSpaceUploadImageResponse, error) {
	path := "/media_space/upload_image"
	resp := new(MediaSpaceUploadImageResponse)
	err := s.client.Upload(ctx, path, "image", filename, resp, sid, mid, tok)
	return resp, err
}

func (s *MediaSpaceServiceOp[T]) UploadImageFromReader(ctx context.Context, sid uint64, mid uint64, tok string, filename string, reader io.Reader) (*MediaSpaceUploadImageResponse, error) {
	path := "/media_space/upload_image"
	resp := new(MediaSpaceUploadImageResponse)
	err := s.client.UploadFromReader(ctx, path, "image", filename, reader, resp, sid, mid, tok)
	return resp, err
}

// UploadVideoPart {"content":"<p>Upload video file by part using the upload_id in initiate_video_upload.<br><br>The request Content-Type of this API should be of multipart/form-data<br><br>&nbsp;</p>","raw_content":[{"name":"paragraph","children":[{"data":"Upload video file by part using the upload_id in initiate_video_upload."},{"name":"softBreak"},{"name":"softBreak"},{"data":"The request Content-Type of this API should be of multipart/form-data"},{"name":"softBreak"},{"name":"softBreak"},{"data":" "}]}]}
// Path: /api/v2/media_space/upload_video_part
// https://open.shopee.com/documents/v2/v2.media_space.upload_video_part?module=91&type=1
func (s *MediaSpaceServiceOp[T]) UploadVideoPart(ctx context.Context, sid uint64, mid uint64, tok string, filename string) (*MediaSpaceUploadVideoPartResponse, error) {
	path := "/media_space/upload_video_part"
	resp := new(MediaSpaceUploadVideoPartResponse)
	err := s.client.Upload(ctx, path, "image", filename, resp, sid, mid, tok)
	return resp, err
}

func (s *MediaSpaceServiceOp[T]) UploadVideoPartFromReader(ctx context.Context, sid uint64, mid uint64, tok string, filename string, reader io.Reader) (*MediaSpaceUploadVideoPartResponse, error) {
	path := "/media_space/upload_video_part"
	resp := new(MediaSpaceUploadVideoPartResponse)
	err := s.client.UploadFromReader(ctx, path, "image", filename, reader, resp, sid, mid, tok)
	return resp, err
}
