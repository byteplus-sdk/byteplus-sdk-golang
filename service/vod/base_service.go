package vod

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"hash/crc64"
	"io"
	"io/ioutil"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/byteplus-sdk/byteplus-sdk-golang/base"
	"github.com/byteplus-sdk/byteplus-sdk-golang/service/vod/models/business"
	"github.com/byteplus-sdk/byteplus-sdk-golang/service/vod/models/request"
	"github.com/byteplus-sdk/byteplus-sdk-golang/service/vod/models/response"
	"github.com/byteplus-sdk/byteplus-sdk-golang/service/vod/upload/consts"
	"github.com/byteplus-sdk/byteplus-sdk-golang/service/vod/upload/model"

	"github.com/avast/retry-go"

	model_base "github.com/byteplus-sdk/byteplus-sdk-golang/service/base/models/base"

	"google.golang.org/protobuf/encoding/protojson"
)

func (p *Vod) GetThirdPartyDrmAuthToken(req *request.VodGetDrmLicenseRequest, tokenExpireTime int) (string, error) {
	if len(req.GetVid()) == 0 {
		return "", errors.New("vid is nil")
	}
	query := url.Values{}
	marshaler := protojson.MarshalOptions{
		Multiline:       false,
		AllowPartial:    false,
		UseProtoNames:   true,
		UseEnumNumbers:  false,
		EmitUnpopulated: false,
	}
	jsonData := marshaler.Format(req)
	reqMap := map[string]interface{}{}
	err := json.Unmarshal([]byte(jsonData), &reqMap)
	if err != nil {
		return "", err
	}
	for k, v := range reqMap {
		var sv string
		switch ov := v.(type) {
		case string:
			sv = ov
		case int:
			sv = strconv.FormatInt(int64(ov), 10)
		case uint:
			sv = strconv.FormatUint(uint64(ov), 10)
		case int8:
			sv = strconv.FormatInt(int64(ov), 10)
		case uint8:
			sv = strconv.FormatUint(uint64(ov), 10)
		case int16:
			sv = strconv.FormatInt(int64(ov), 10)
		case uint16:
			sv = strconv.FormatUint(uint64(ov), 10)
		case int32:
			sv = strconv.FormatInt(int64(ov), 10)
		case uint32:
			sv = strconv.FormatUint(uint64(ov), 10)
		case int64:
			sv = strconv.FormatInt(ov, 10)
		case uint64:
			sv = strconv.FormatUint(ov, 10)
		case bool:
			sv = strconv.FormatBool(ov)
		case float32:
			sv = strconv.FormatFloat(float64(ov), 'f', -1, 32)
		case float64:
			sv = strconv.FormatFloat(ov, 'f', -1, 64)
		case []byte:
			sv = string(ov)
		default:
			v2, e2 := json.Marshal(ov)
			if e2 != nil {
				return "", e2
			}
			sv = string(v2)
		}
		query.Set(k, sv)
	}
	if tokenExpireTime > 0 {
		query.Add("X-Expires", strconv.Itoa(tokenExpireTime))
	}
	if getThirdPartyDrmAuthToken, err := p.GetSignUrl("GetDrmLicense", query); err == nil {
		ret := map[string]string{}
		ret["GetThirdPartyDrmAuthToken"] = getThirdPartyDrmAuthToken
		ret["TokenVersion"] = "V2"
		b, err := json.Marshal(ret)
		if err != nil {
			return "", err
		}
		return base64.StdEncoding.EncodeToString(b), nil
	} else {
		return "", err
	}
}

func (p *Vod) GetSubtitleAuthToken(req *request.VodGetSubtitleInfoListRequest, tokenExpireTime int) (string, error) {
	if len(req.GetVid()) == 0 {
		return "", errors.New("vid is nil")
	}
	query := url.Values{
		"Vid":    []string{req.GetVid()},
		"Status": []string{"Published"},
	}

	if tokenExpireTime > 0 {
		query.Add("X-Expires", strconv.Itoa(tokenExpireTime))
	}

	if getSubtitleInfoAuthToken, err := p.GetSignUrl("GetSubtitleInfoList", query); err == nil {
		ret := map[string]string{}
		ret["GetSubtitleAuthToken"] = getSubtitleInfoAuthToken
		b, err := json.Marshal(ret)
		if err != nil {
			return "", err
		}
		return base64.StdEncoding.EncodeToString(b), nil
	} else {
		return "", err
	}
}

func (p *Vod) GetPrivateDrmAuthToken(req *request.VodGetPrivateDrmPlayAuthRequest, tokenExpireTime int) (string, error) {
	if len(req.GetVid()) == 0 {
		return "", errors.New("传入的Vid为空")
	}
	query := url.Values{
		"Vid": []string{req.GetVid()},
	}

	if len(req.GetPlayAuthIds()) > 0 {
		query.Add("PlayAuthIds", req.GetPlayAuthIds())
	}
	if len(req.GetDrmType()) > 0 {
		query.Add("DrmType", req.GetDrmType())
		switch req.GetDrmType() {
		case "appdevice", "webdevice":
			if len(req.GetUnionInfo()) == 0 {
				return "", errors.New("invalid unionInfo")
			}
		}
	}
	if len(req.GetUnionInfo()) > 0 {
		query.Add("UnionInfo", req.GetUnionInfo())
	}
	if tokenExpireTime > 0 {
		query.Add("X-Expires", strconv.Itoa(tokenExpireTime))
	}

	if getPrivateDrmAuthToken, err := p.GetSignUrl("GetPrivateDrmPlayAuth", query); err == nil {
		return getPrivateDrmAuthToken, nil
	} else {
		return "", err
	}
}

func (p *Vod) GetPlayAuthToken(req *request.VodGetPlayInfoRequest, tokenExpireTime int) (string, error) {
	if len(req.GetVid()) == 0 {
		return "", errors.New("传入的Vid为空")
	}
	query := url.Values{}
	marshaler := protojson.MarshalOptions{
		Multiline:       false,
		AllowPartial:    false,
		UseProtoNames:   true,
		UseEnumNumbers:  false,
		EmitUnpopulated: false,
	}
	jsonData := marshaler.Format(req)
	reqMap := map[string]interface{}{}
	err := json.Unmarshal([]byte(jsonData), &reqMap)
	if err != nil {
		return "", err
	}
	for k, v := range reqMap {
		var sv string
		switch ov := v.(type) {
		case string:
			sv = ov
		case int:
			sv = strconv.FormatInt(int64(ov), 10)
		case uint:
			sv = strconv.FormatUint(uint64(ov), 10)
		case int8:
			sv = strconv.FormatInt(int64(ov), 10)
		case uint8:
			sv = strconv.FormatUint(uint64(ov), 10)
		case int16:
			sv = strconv.FormatInt(int64(ov), 10)
		case uint16:
			sv = strconv.FormatUint(uint64(ov), 10)
		case int32:
			sv = strconv.FormatInt(int64(ov), 10)
		case uint32:
			sv = strconv.FormatUint(uint64(ov), 10)
		case int64:
			sv = strconv.FormatInt(ov, 10)
		case uint64:
			sv = strconv.FormatUint(ov, 10)
		case bool:
			sv = strconv.FormatBool(ov)
		case float32:
			sv = strconv.FormatFloat(float64(ov), 'f', -1, 32)
		case float64:
			sv = strconv.FormatFloat(ov, 'f', -1, 64)
		case []byte:
			sv = string(ov)
		default:
			v2, e2 := json.Marshal(ov)
			if e2 != nil {
				return "", e2
			}
			sv = string(v2)
		}
		query.Set(k, sv)
	}
	if tokenExpireTime > 0 {
		query.Add("X-Expires", strconv.Itoa(tokenExpireTime))
	}
	if getPlayInfoToken, err := p.GetSignUrl("GetPlayInfo", query); err == nil {
		ret := map[string]string{}
		ret["GetPlayInfoToken"] = getPlayInfoToken
		ret["TokenVersion"] = "V2"
		b, err := json.Marshal(ret)
		if err != nil {
			return "", err
		}
		return base64.StdEncoding.EncodeToString(b), nil
	} else {
		return "", err
	}
}

func (p *Vod) GetFairPlayCertSignUrl(certId string, expireTime int) (string, error) {
	if len(certId) == 0 {
		return "", errors.New("CertId is empty")
	}
	query := url.Values{}
	query.Set("CertId", certId)
	if expireTime > 0 {
		query.Add("X-Expires", strconv.Itoa(expireTime))
	}
	rawQuery, err := p.GetSignUrl("GetFairPlayCert", query)
	if err != nil {
		return "", err
	}
	u := url.URL{
		Scheme:   p.ServiceInfo.Scheme,
		Host:     p.ServiceInfo.Host,
		Path:     p.ApiInfoList["GetFairPlayCert"].Path,
		RawQuery: rawQuery,
	}
	return u.String(), nil
}

func (p *Vod) UploadObjectWithCallback(filePath string, spaceName string, callbackArgs string, fileName, fileExtension string, funcs string) (*response.VodCommitUploadInfoResponse, int, error) {
	file, err := os.Open(filepath.Clean(filePath))
	if err != nil {
		return nil, -1, err
	}
	defer file.Close()
	stat, err := file.Stat()
	if err != nil {
		return nil, -1, err
	}
	return p.UploadMediaInner(file, stat.Size(), spaceName, "object", callbackArgs, funcs, fileName, fileExtension, "", 0)
}

func (p *Vod) UploadObjectWithCallbackV2(uploadReq *request.VodUploadObjectRequest) (*response.VodCommitUploadInfoResponse, int, error) {
	file, err := os.Open(filepath.Clean(uploadReq.FilePath))
	if err != nil {
		return nil, -1, err
	}
	defer file.Close()
	stat, err := file.Stat()
	if err != nil {
		return nil, -1, err
	}

	req := &VodUploadMediaInnerFuncRequest{
		FilePath:          uploadReq.FilePath,
		Rd:                file,
		Size:              stat.Size(),
		SpaceName:         uploadReq.SpaceName,
		FileType:          "object",
		CallbackArgs:      uploadReq.CallbackArgs,
		Funcs:             uploadReq.Functions,
		FileName:          uploadReq.FileName,
		FileExtension:     uploadReq.FileExtension,
		UploadHostPrefer:  uploadReq.UploadHostPrefer,
		ClientNetWorkMode: uploadReq.GetClientNetWorkMode(),
	}
	return p.UploadMediaInnerV2(req)
}

func (p *Vod) CreateSha1HlsDrmAuthToken(expireSeconds int64) (auth string, err error) {
	return p.createHlsDrmAuthToken(DSAHmacSha1, expireSeconds)
}
func (p *Vod) createHlsDrmAuthToken(authAlgorithm string, expireSeconds int64) (string, error) {
	if expireSeconds == 0 {
		return "", errors.New("invalid expire")
	}

	token, err := createAuth(authAlgorithm, Version2, p.ServiceInfo.Credentials.AccessKeyID,
		p.ServiceInfo.Credentials.SecretAccessKey, p.ServiceInfo.Credentials.Region, expireSeconds)
	if err != nil {
		return "", err
	}

	query := url.Values{}
	query.Set("DrmAuthToken", token)
	query.Set("X-Expires", strconv.FormatInt(expireSeconds, 10))
	if getAuth, err := p.GetSignUrl("GetHlsDecryptionKey", query); err == nil {
		return getAuth, nil
	} else {
		return "", err
	}
}
func (p *Vod) UploadMediaWithCallback(mediaRequset *request.VodUploadMediaRequest) (*response.VodCommitUploadInfoResponse, int, error) {
	file, err := os.Open(filepath.Clean(mediaRequset.GetFilePath()))
	if err != nil {
		return nil, -1, err
	}
	defer file.Close()
	stat, err := file.Stat()
	if err != nil {
		return nil, -1, err
	}

	req := &VodUploadMediaInnerFuncRequest{
		FilePath:             mediaRequset.GetFilePath(),
		Rd:                   file,
		Size:                 stat.Size(),
		SpaceName:            mediaRequset.GetSpaceName(),
		CallbackArgs:         mediaRequset.GetCallbackArgs(),
		Funcs:                mediaRequset.GetFunctions(),
		FileName:             mediaRequset.GetFileName(),
		FileExtension:        mediaRequset.GetFileExtension(),
		VodUploadSource:      mediaRequset.GetVodUploadSource(),
		StorageClass:         mediaRequset.GetStorageClass(),
		UploadHostPrefer:     mediaRequset.GetUploadHostPrefer(),
		SupportParseManifest: mediaRequset.GetSupportParseManifest(),
		ClientNetWorkMode:    mediaRequset.GetClientNetWorkMode(),
	}
	return p.UploadMediaInnerV2(req)
}

func (p *Vod) UploadMaterialWithCallback(materialRequest *request.VodUploadMaterialRequest) (*response.VodCommitUploadInfoResponse, int, error) {
	file, err := os.Open(filepath.Clean(materialRequest.GetFilePath()))
	if err != nil {
		return nil, -1, err
	}
	defer file.Close()
	stat, err := file.Stat()
	if err != nil {
		return nil, -1, err
	}

	req := &VodUploadMediaInnerFuncRequest{
		FilePath:          materialRequest.FilePath,
		Rd:                file,
		Size:              stat.Size(),
		SpaceName:         materialRequest.SpaceName,
		FileType:          materialRequest.FileType,
		CallbackArgs:      materialRequest.CallbackArgs,
		Funcs:             materialRequest.Functions,
		FileName:          materialRequest.FileName,
		FileExtension:     materialRequest.FileExtension,
		UploadHostPrefer:  materialRequest.UploadHostPrefer,
		ClientNetWorkMode: materialRequest.GetClientNetWorkMode(),
	}
	return p.UploadMediaInnerV2(req)
}

func (p *Vod) parseM3U8Manifest(spaceName, manifestPath string) (*M3U8ParseResult, error) {
	result := &M3U8ParseResult{
		MainManifestPath: manifestPath,
		Segments:         make([]*M3U8SegmentInfo, 0),
	}
	seenFiles := make(map[string]bool)
	var parse func(string, string) error
	parse = func(currentPath string, relativePathPrefix string) error {
		manifestContent, err := ioutil.ReadFile(currentPath)
		if err != nil {
			return err
		}
		req := &request.VodParseUploadManifestRequest{
			SpaceName:       spaceName,
			ManifestType:    "m3u8",
			ManifestContent: string(manifestContent),
		}
		resp, _, err := p.ParseUploadManifest(req)
		if err != nil {
			return err
		}
		manifestDir := filepath.Dir(currentPath)
		if resp.GetResult() != nil && resp.GetResult().GetData() != nil {
			for _, segment := range resp.GetResult().GetData().GetMediaSegments() {
				segmentPath := filepath.Join(manifestDir, segment)
				if seenFiles[segmentPath] {
					continue
				}
				seenFiles[segmentPath] = true
				segmentFileName := segment
				if relativePathPrefix != "" {
					segmentFileName = filepath.Join(relativePathPrefix, segmentFileName)
				}
				if strings.HasSuffix(strings.ToLower(segmentPath), ".m3u8") {
					subRelativePathPrefix := filepath.Dir(segmentFileName)
					if subRelativePathPrefix == "." {
						subRelativePathPrefix = ""
					}
					err = parse(segmentPath, subRelativePathPrefix)
					if err != nil {
						return err
					}
				}
				result.Segments = append(result.Segments, &M3U8SegmentInfo{
					FilePath: segmentPath,
					FileName: segmentFileName,
				})
			}
		}
		return nil
	}
	err := parse(manifestPath, "")
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (p *Vod) uploadM3U8Segments(uploadMediaInnerRequest *VodUploadMediaInnerFuncRequest, segments []*M3U8SegmentInfo) (r *response.VodCommitUploadInfoResponse, c int, e error) {
	var pathPrefix string
	if uploadMediaInnerRequest.FileName != "" {
		pathPrefix = filepath.Dir(uploadMediaInnerRequest.FileName)
		if pathPrefix != "." {
			pathPrefix += "/"
		} else {
			pathPrefix = ""
		}
	}
	for _, segment := range segments {
		segmentFileName := pathPrefix + segment.FileName
		fileExt := filepath.Ext(segmentFileName)
		if err := retry.Do(func() error {
			if uploadMediaInnerRequest.ClientNetWorkMode == consts.NetworkModeVpcTos {
				r, c, e = p.UploadObjectWithCallbackV2(&request.VodUploadObjectRequest{
					FilePath:          segment.FilePath,
					SpaceName:         uploadMediaInnerRequest.SpaceName,
					CallbackArgs:      uploadMediaInnerRequest.CallbackArgs,
					Functions:         uploadMediaInnerRequest.Funcs,
					FileName:          segmentFileName,
					FileExtension:     fileExt,
					UploadHostPrefer:  uploadMediaInnerRequest.UploadHostPrefer,
					ClientNetWorkMode: uploadMediaInnerRequest.ClientNetWorkMode,
				})
			} else {
				r, c, e = p.UploadObjectWithCallback(segment.FilePath, uploadMediaInnerRequest.SpaceName, uploadMediaInnerRequest.CallbackArgs, segmentFileName, fileExt, uploadMediaInnerRequest.Funcs)
			}
			return e
		}, retry.Attempts(3), retry.LastErrorOnly(true), retry.Delay(100*time.Millisecond), retry.MaxDelay(1*time.Second)); err != nil {
			return r, c, err
		}
	}
	return r, c, nil
}

func (p *Vod) UploadMediaInner(rd io.Reader, size int64, spaceName string, fileType, callbackArgs string, funcs string, fileName, fileExtension, vodUploadSource string, storageClass int32) (*response.VodCommitUploadInfoResponse, int, error) {
	req := &VodUploadFuncRequest{
		Rd:            rd,
		Size:          size,
		SpaceName:     spaceName,
		FileType:      fileType,
		FileName:      fileName,
		FileExtension: fileExtension,
		StorageClass:  storageClass,
	}

	logId, sessionKey, err, code := p.Upload(req)
	if err != nil {
		return p.fillCommitUploadInfoResponseWhenError(logId, err.Error()), code, err
	}

	commitRequest := &request.VodCommitUploadInfoRequest{
		SpaceName:       spaceName,
		SessionKey:      sessionKey,
		CallbackArgs:    callbackArgs,
		Functions:       funcs,
		VodUploadSource: vodUploadSource,
	}

	var (
		commitResp *response.VodCommitUploadInfoResponse
	)
	retry.Do(func() error {
		commitResp, code, err = p.CommitUploadInfo(commitRequest)
		if err != nil {
			if code < http.StatusInternalServerError {
				// 非5xx错误直接return
				return nil
			}
			return err
		}
		if commitResp.GetResponseMetadata().GetError() != nil && commitResp.GetResponseMetadata().GetError().GetCode() != "0" {
			return fmt.Errorf("%+v", *commitResp.GetResponseMetadata().GetError())
		}
		return nil
	}, retry.Attempts(3))

	return commitResp, code, err
}

func (p *Vod) UploadMediaInnerV2(uploadMediaInnerRequest *VodUploadMediaInnerFuncRequest) (*response.VodCommitUploadInfoResponse, int, error) {
	if uploadMediaInnerRequest.SupportParseManifest && strings.HasSuffix(strings.ToLower(uploadMediaInnerRequest.FilePath), ".m3u8") {
		parseResult, err := p.parseM3U8Manifest(uploadMediaInnerRequest.SpaceName, uploadMediaInnerRequest.FilePath)
		if err != nil {
			return nil, -1, err
		}
		tsResp, code, err := p.uploadM3U8Segments(uploadMediaInnerRequest, parseResult.Segments)
		if err != nil {
			return tsResp, code, err
		}
	}

	req := &VodUploadFuncRequest{
		FilePath:          uploadMediaInnerRequest.FilePath,
		Rd:                uploadMediaInnerRequest.Rd,
		Size:              uploadMediaInnerRequest.Size,
		SpaceName:         uploadMediaInnerRequest.SpaceName,
		FileType:          uploadMediaInnerRequest.FileType,
		FileName:          uploadMediaInnerRequest.FileName,
		FileExtension:     uploadMediaInnerRequest.FileExtension,
		StorageClass:      uploadMediaInnerRequest.StorageClass,
		UploadHostPrefer:  uploadMediaInnerRequest.UploadHostPrefer,
		ClientNetWorkMode: uploadMediaInnerRequest.ClientNetWorkMode,
	}

	logId, sessionKey, err, code := p.Upload(req)
	if err != nil {
		return p.fillCommitUploadInfoResponseWhenError(logId, err.Error()), code, err
	}

	commitRequest := &request.VodCommitUploadInfoRequest{
		SpaceName:       uploadMediaInnerRequest.SpaceName,
		SessionKey:      sessionKey,
		CallbackArgs:    uploadMediaInnerRequest.CallbackArgs,
		Functions:       uploadMediaInnerRequest.Funcs,
		VodUploadSource: uploadMediaInnerRequest.VodUploadSource,
	}

	var (
		commitResp *response.VodCommitUploadInfoResponse
	)
	retry.Do(func() error {
		commitResp, code, err = p.CommitUploadInfo(commitRequest)
		if err != nil {
			if code < http.StatusInternalServerError {
				// 非5xx错误直接return
				return nil
			}
			return err
		}
		if commitResp.GetResponseMetadata().GetError() != nil && commitResp.GetResponseMetadata().GetError().GetCode() != "0" {
			return fmt.Errorf("%+v", *commitResp.GetResponseMetadata().GetError())
		}
		return nil
	}, retry.Attempts(3))

	return commitResp, code, err
}

func (p *Vod) GetUploadAuthWithExpiredTime(expiredTime time.Duration) (*base.SecurityToken2, error) {
	inlinePolicy := new(base.Policy)
	actions := []string{"vod:ApplyUploadInfo", "vod:CommitUploadInfo"}
	resources := make([]string, 0)
	statement := base.NewAllowStatement(actions, resources)
	inlinePolicy.Statement = append(inlinePolicy.Statement, statement)
	return p.SignSts2(inlinePolicy, expiredTime)
}

func (p *Vod) GetUploadAuth() (*base.SecurityToken2, error) {
	return p.GetUploadAuthWithExpiredTime(time.Hour)
}

func (p *Vod) fillCommitUploadInfoResponseWhenError(logId, errMsg string) *response.VodCommitUploadInfoResponse {
	commitUploadInfoRespone := &response.VodCommitUploadInfoResponse{
		ResponseMetadata: &model_base.ResponseMetadata{
			RequestId: logId,
			Service:   "vod",
			Error:     &model_base.ResponseError{Message: errMsg},
		},
	}
	return commitUploadInfoRespone
}

func (p *Vod) Upload(vodUploadFuncRequest *VodUploadFuncRequest) (string, string, error, int) {
	if vodUploadFuncRequest.Size == 0 {
		return "", "", fmt.Errorf("file size is zero"), http.StatusBadRequest
	}

	applyRequest := &request.VodApplyUploadInfoRequest{
		SpaceName:        vodUploadFuncRequest.SpaceName,
		FileType:         vodUploadFuncRequest.FileType,
		FileName:         vodUploadFuncRequest.FileName,
		FileExtension:    vodUploadFuncRequest.FileExtension,
		StorageClass:     vodUploadFuncRequest.StorageClass,
		UploadHostPrefer: vodUploadFuncRequest.UploadHostPrefer,
	}
	if vodUploadFuncRequest.ClientNetWorkMode == consts.NetworkModeVpcTos {
		applyRequest.FileSize = float64(vodUploadFuncRequest.Size)
		applyRequest.ClientNetWorkMode = vodUploadFuncRequest.ClientNetWorkMode
	}

	resp, code, err := p.ApplyUploadInfo(applyRequest)
	logId := resp.GetResponseMetadata().GetRequestId()
	if err != nil {
		return logId, "", err, code
	}

	if resp.ResponseMetadata.Error != nil && resp.ResponseMetadata.Error.Code != "0" {
		return logId, "", fmt.Errorf("%+v", resp.ResponseMetadata.Error), code
	}

	// vpc upload
	if vpcUploadAddress := resp.GetResult().GetData().GetVpcTosUploadAddress(); vpcUploadAddress != nil {
		err := p.vpcUpload(vpcUploadAddress, vodUploadFuncRequest)
		if err != nil {
			return logId, "", err, http.StatusBadRequest
		}
		uploadAddress := resp.GetResult().GetData().GetUploadAddress()
		oid := uploadAddress.StoreInfos[0].GetStoreUri()
		sessionKey := uploadAddress.GetSessionKey()
		return oid, sessionKey, nil, http.StatusOK
	}

	uploadAddress := resp.GetResult().GetData().GetUploadAddress()
	if uploadAddress != nil {
		if len(uploadAddress.GetUploadHosts()) == 0 {
			return logId, "", fmt.Errorf("no tos host found"), http.StatusBadRequest
		}
		if len(uploadAddress.GetStoreInfos()) == 0 && (uploadAddress.GetStoreInfos()[0] == nil) {
			return logId, "", fmt.Errorf("no store info found"), http.StatusBadRequest
		}

		tosHost := uploadAddress.GetUploadHosts()[0]
		oid := uploadAddress.StoreInfos[0].GetStoreUri()
		sessionKey := uploadAddress.GetSessionKey()
		auth := uploadAddress.GetStoreInfos()[0].GetAuth()
		client := p.uploadHTTPClient()

		if int(vodUploadFuncRequest.Size) < consts.MinChunckSize {
			bts, err := ioutil.ReadAll(vodUploadFuncRequest.Rd)
			if err != nil {
				return logId, "", err, http.StatusBadRequest
			}
			if err := p.directUpload(tosHost, oid, auth, bts, client, vodUploadFuncRequest.StorageClass); err != nil {
				return logId, "", err, http.StatusBadRequest
			}
		} else {
			uploadPart := model.UploadPartCommon{
				TosHost: tosHost,
				Oid:     oid,
				Auth:    auth,
			}
			if err := p.chunkUpload(vodUploadFuncRequest.Rd, uploadPart, client, vodUploadFuncRequest.Size, true, vodUploadFuncRequest.StorageClass); err != nil {
				return logId, "", err, http.StatusBadRequest
			}
		}
		return oid, sessionKey, nil, http.StatusOK
	}
	return logId, "", errors.New("upload address not exist"), http.StatusBadRequest
}

func (p *Vod) uploadHTTPClient() *http.Client {
	return &http.Client{
		Transport: p.Client.Client.Transport,
	}
}

func (p *Vod) directUpload(tosHost string, oid string, auth string, fileBytes []byte, client *http.Client, storageClass int32) error {
	checkSum := fmt.Sprintf("%08x", crc32.ChecksumIEEE(fileBytes))
	url := fmt.Sprintf("https://%s/%s", tosHost, oid)
	req, err := http.NewRequest("PUT", url, bytes.NewReader(fileBytes))
	if err != nil {
		return err
	}
	req.Header.Set("Content-CRC32", checkSum)
	req.Header.Set("Authorization", auth)

	if storageClass == int32(business.StorageClassType_Archive) {
		req.Header.Set("X-Upload-Storage-Class", "archive")
	}

	rsp, err := client.Do(req)
	if err != nil {
		return err
	}
	b, err := ioutil.ReadAll(rsp.Body)
	defer rsp.Body.Close()
	if err != nil {
		return err
	}
	res := &model.UploadPartCommonResponse{}
	if err := json.Unmarshal(b, res); err != nil {
		return err
	}
	if res.Success != 0 {
		return errors.New(res.Error.Message)
	}
	return nil
}

func (p *Vod) chunkUpload(rd io.Reader, uploadPart model.UploadPartCommon, client *http.Client, size int64, isLargeFile bool, storageClass int32) error {
	uploadID, err := p.initUploadPart(uploadPart.TosHost, uploadPart.Oid, uploadPart.Auth, client, isLargeFile, storageClass)
	if err != nil {
		return err
	}
	cur := make([]byte, consts.MinChunckSize)
	parts := make([]string, 0)

	num := size / consts.MinChunckSize
	cnt := 0
	lastNum := int(num) - 1

	// 读 n-1 片并上传上去
	objectContentType := ""
	var part string
	var ct string
	for i := 0; i < lastNum; i++ {
		n, err := io.ReadFull(rd, cur)
		if err != nil {
			return err
		}
		cnt += n
		partNumber := i
		if isLargeFile {
			partNumber++
		}
		err = retry.Do(func() error {
			part, ct, err = p.uploadPart(uploadPart, uploadID, partNumber, cur, client, isLargeFile, storageClass)
			if partNumber == 1 && err == nil {
				objectContentType = ct
			}
			return err
		}, retry.Attempts(3))
		if err != nil {
			return err
		}
		parts = append(parts, part)
	}
	// 读 n 和 n+1片（如有）上传上去
	bts, err := ioutil.ReadAll(rd)
	if err != nil {
		return err
	}
	total := len(bts) + cnt
	if total != int(size) {
		return errors.New(fmt.Sprintf("last part download size mismatch ,download %d , size %d", total, size))
	}
	if isLargeFile {
		lastNum++
	}
	err = retry.Do(func() error {
		part, ct, err = p.uploadPart(uploadPart, uploadID, lastNum, bts, client, isLargeFile, storageClass)
		return err
	}, retry.Attempts(3))
	if err != nil {
		return err
	}
	parts = append(parts, part)
	uploadPart.ObjectContentType = objectContentType
	return p.uploadMergePart(uploadPart, uploadID, parts, client, isLargeFile, storageClass)
}

func (p *Vod) initUploadPart(tosHost string, oid string, auth string, client *http.Client, isLargeFile bool, storageClass int32) (string, error) {
	url := fmt.Sprintf("https://%s/%s?uploads", tosHost, oid)
	req, err := http.NewRequest("PUT", url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", auth)
	if isLargeFile {
		req.Header.Set("X-Storage-Mode", "gateway")
	}
	if storageClass == int32(business.StorageClassType_Archive) {
		req.Header.Set("X-Upload-Storage-Class", "archive")
	}
	rsp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	b, err := ioutil.ReadAll(rsp.Body)
	defer rsp.Body.Close()
	if err != nil {
		return "", err
	}
	res := &model.InitPartResponse{}
	if err := json.Unmarshal(b, res); err != nil {
		return "", err
	}
	if res.Success != 0 {
		return "", errors.New(res.Error.Message)
	}
	return res.PayLoad.UploadID, nil
}

func (p *Vod) uploadPart(uploadPart model.UploadPartCommon, uploadID string, partNumber int, data []byte, client *http.Client, isLargeFile bool, storageClass int32) (string, string, error) {
	url := fmt.Sprintf("https://%s/%s?partNumber=%d&uploadID=%s", uploadPart.TosHost, uploadPart.Oid, partNumber, uploadID)
	checkSum := fmt.Sprintf("%08x", crc32.ChecksumIEEE(data))
	req, err := http.NewRequest("PUT", url, bytes.NewReader(data))
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Content-CRC32", checkSum)
	req.Header.Set("Authorization", uploadPart.Auth)
	if isLargeFile {
		req.Header.Set("X-Storage-Mode", "gateway")
	}
	if storageClass == int32(business.StorageClassType_Archive) {
		req.Header.Set("X-Upload-Storage-Class", "archive")
	}

	rsp, err := client.Do(req)
	if err != nil {
		return "", "", err
	}
	b, err := ioutil.ReadAll(rsp.Body)
	defer rsp.Body.Close()
	if err != nil {
		return "", "", err
	}
	res := &model.UploadPartResponse{}
	if err := json.Unmarshal(b, res); err != nil {
		return "", "", err
	}
	if res.Success != 0 {
		return "", "", errors.New(res.Error.Message)
	}
	return checkSum, res.PayLoad.Meta.ObjectContentType, nil
}

func (p *Vod) uploadMergePart(uploadPart model.UploadPartCommon, uploadID string, checkSum []string, client *http.Client, isLargeFile bool, storageClass int32) error {
	url := fmt.Sprintf("https://%s/%s?uploadID=%s", uploadPart.TosHost, uploadPart.Oid, uploadID)
	body, err := p.genMergeBody(checkSum)
	if err != nil {
		return err
	}
	req, err := http.NewRequest("PUT", url, bytes.NewReader([]byte(body)))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", uploadPart.Auth)
	if isLargeFile {
		req.Header.Set("X-Storage-Mode", "gateway")
	}
	if storageClass == int32(business.StorageClassType_Archive) {
		req.Header.Set("X-Upload-Storage-Class", "archive")
		if uploadPart.ObjectContentType != "" {
			q := req.URL.Query()
			q.Add("ObjectContentType", uploadPart.ObjectContentType)
			req.URL.RawQuery = q.Encode()
		}
	}

	rsp, err := client.Do(req)
	if err != nil {
		return err
	}
	b, err := ioutil.ReadAll(rsp.Body)
	defer rsp.Body.Close()
	if err != nil {
		return err
	}
	res := &model.UploadMergeResponse{}
	if err := json.Unmarshal(b, res); err != nil {
		return err
	}
	if res.Success != 0 {
		return errors.New(res.Error.Message)
	}
	return nil
}

func (p *Vod) genMergeBody(checkSum []string) (string, error) {
	if len(checkSum) == 0 {
		return "", errors.New("body crc32 empty")
	}
	s := make([]string, len(checkSum))
	for partNumber, crc := range checkSum {
		s[partNumber] = fmt.Sprintf("%d:%s", partNumber, crc)
	}
	return strings.Join(s, ","), nil
}

func crc64ecma(f io.Reader) (string, error) {
	crc64Hash := crc64.New(crc64.MakeTable(crc64.ECMA))
	if _, err := io.Copy(crc64Hash, f); err != nil {
		return "", errors.New("crc64")
	}
	return fmt.Sprintf("%v", crc64Hash.Sum64()), nil
}

func (p *Vod) vpcUpload(vpcUploadAddress *business.VpcTosUploadAddress, vodUploadFuncRequest *VodUploadFuncRequest) error {
	if vpcUploadAddress == nil {
		return errors.New("nil VpcUploadAddress")
	}

	if vpcUploadAddress.GetQuickCompleteMode() == "enable" {
		return nil
	}
	param := model.UploadPartCommon{
		Client:   &http.Client{Timeout: 900 * time.Second},
		FileSize: vodUploadFuncRequest.Size,
	}

	if vpcUploadAddress.GetUploadMode() == "direct" {
		return p.vpcPut(vpcUploadAddress, vodUploadFuncRequest.FilePath, param)
	} else if vpcUploadAddress.GetUploadMode() == "part" {
		return p.vpcPartUpload(vpcUploadAddress.GetPartUploadInfo(), vodUploadFuncRequest.FilePath, param)
	}

	return nil
}

func (p *Vod) vpcPartUpload(partUploadInfo *business.PartUploadInfo, filePath string, param model.UploadPartCommon) error {
	if partUploadInfo == nil {
		return errors.New("empty partInfo")
	}
	size := param.FileSize
	chunkSize := partUploadInfo.GetPartSize()
	totalNum := size / chunkSize
	lastPartSize := size % chunkSize

	if (int64(len(partUploadInfo.GetPartPutUrls())) != totalNum+1 && lastPartSize > 0) ||
		(int64(len(partUploadInfo.GetPartPutUrls())) != totalNum && lastPartSize == 0) {
		return errors.New("mismatch part upload")
	}
	f, err := os.Open(filePath)
	if err != nil {
		return errors.New("file open")
	}
	defer f.Close()

	offset := int64(0)
	partsInfo := &model.VpcUploadPartsInfo{
		Parts: make([]*model.VpcUploadPartInfo, 0),
	}
	for i := 0; i < len(partUploadInfo.GetPartPutUrls())-1; i++ {
		partUrl := partUploadInfo.GetPartPutUrls()[i]
		etag, err := p.vpcPartPut(f, partUrl, offset, chunkSize, param)
		if err != nil {
			return err
		}
		partsInfo.Parts = append(partsInfo.Parts, &model.VpcUploadPartInfo{
			PartNumber: i + 1,
			ETag:       etag,
		})
		offset += chunkSize
	}

	lastChunkSize := size - offset
	lastPartIndex := len(partUploadInfo.GetPartPutUrls()) - 1
	etag, err := p.vpcPartPut(f, partUploadInfo.GetPartPutUrls()[lastPartIndex], offset, lastChunkSize, param)
	if err != nil {
		return err
	}
	partsInfo.Parts = append(partsInfo.Parts, &model.VpcUploadPartInfo{
		PartNumber: lastPartIndex + 1,
		ETag:       etag,
	})

	return p.vpcPost(partUploadInfo, partsInfo, param)
}

func (p *Vod) vpcPartPut(f *os.File, putUrl string, offset, size int64, param model.UploadPartCommon) (string, error) {
	client := param.Client
	sectionReader := io.NewSectionReader(f, offset, size)
	hashCrc64, err := crc64ecma(sectionReader)
	if err != nil {
		return "", errors.New("crc64")
	}
	_, err = sectionReader.Seek(0, 0)
	if err != nil {
		return "", errors.New("reader seek")
	}

	_, err = url.Parse(putUrl)
	if err != nil {
		return "", errors.New("putUrl is invalid")
	}

	req, err := http.NewRequest("PUT", putUrl, sectionReader)
	if err != nil {
		return "", err
	}

	rsp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer rsp.Body.Close()

	if rsp.StatusCode != http.StatusOK {
		logId := rsp.Header.Get("x-tos-request-id")
		return "", errors.New("put error:" + logId)
	}

	resCrc64 := rsp.Header.Get("x-tos-hash-crc64ecma")
	if resCrc64 != hashCrc64 {
		return "", errors.New("integrity check failed")
	}
	etag := rsp.Header.Get("ETag")

	return etag, nil
}

func (p *Vod) vpcPut(vpcUploadAddress *business.VpcTosUploadAddress, filePath string, param model.UploadPartCommon) error {
	client := param.Client
	putUrl := vpcUploadAddress.GetPutUrl()
	_, err := url.Parse(putUrl)
	if err != nil {
		return errors.New("putUrl parse failed")
	}
	f, err := os.Open(filePath)
	if err != nil {
		return errors.New("file open")
	}
	defer f.Close()
	hashCrc64, err := crc64ecma(f)
	if err != nil {
		return errors.New("crc64")
	}
	_, err = f.Seek(0, 0)
	if err != nil {
		return errors.New("file seek")
	}

	req, err := http.NewRequest("PUT", putUrl, f)
	if err != nil {
		return err
	}
	for key, value := range vpcUploadAddress.GetPutUrlHeaders() {
		req.Header.Set(key, value)
	}

	rsp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer rsp.Body.Close()

	if rsp.StatusCode != http.StatusOK {
		logId := rsp.Header.Get("x-tos-request-id")
		return errors.New("put error:" + logId)
	}

	resCrc64 := rsp.Header.Get("x-tos-hash-crc64ecma")
	if resCrc64 != hashCrc64 {
		return errors.New("integrity check failed")
	}

	return nil
}

func (p *Vod) vpcPost(partUploadInfo *business.PartUploadInfo, partsInfo *model.VpcUploadPartsInfo, param model.UploadPartCommon) error {
	client := param.Client
	postUrl := partUploadInfo.GetCompletePartUrl()
	_, err := url.Parse(postUrl)
	if err != nil {
		return errors.New("postUrl is invalid")
	}

	bodyBytes, err := json.Marshal(partsInfo)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", postUrl, bytes.NewReader(bodyBytes))
	if err != nil {
		return err
	}
	for key, value := range partUploadInfo.GetCompleteUrlHeaders() {
		req.Header.Set(key, value)
	}

	rsp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer rsp.Body.Close()

	if rsp.StatusCode != http.StatusOK {
		logId := rsp.Header.Get("x-tos-request-id")
		return errors.New("post error:" + logId)
	}

	return nil
}
