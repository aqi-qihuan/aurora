package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/aurora-go/aurora/internal/config"
	"github.com/aurora-go/aurora/internal/constant"
	"github.com/aurora-go/aurora/internal/dto"
	"github.com/aurora-go/aurora/internal/util"
)

// QQOAuthService QQ OAuth登录服务 (对标Java QQLoginStrategyImpl)
// 完整OAuth2.0流程: 获取授权URL → 回调验证Token → 获取用户信息 → 自动注册/登录
type QQOAuthService struct {
	qqCfg  config.QQConfig
	userSvc *UserAuthService
	tokenSvc *TokenService
	logger  *slog.Logger
	client  *http.Client
}

// NewQQOAuthService 创建QQ OAuth服务实例
func NewQQOAuthService(
	qqCfg config.QQConfig,
	userSvc *UserAuthService,
	tokenSvc *TokenService,
	logger *slog.Logger,
) *QQOAuthService {
	return &QQOAuthService{
		qqCfg:   qqCfg,
		userSvc: userSvc,
		tokenSvc: tokenSvc,
		logger:  logger,
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

// ===== 对外接口 (对标Java SocialLoginStrategy) =====

// GetAuthorizationURL 生成QQ OAuth授权URL (前端跳转用)
func (s *QQOAuthService) GetAuthorizationURL(redirectURI string) string {
	params := url.Values{}
	params.Set("response_type", "code")
	params.Set("client_id", s.qqCfg.AppID)
	params.Set("redirect_uri", redirectURI)
	params.Set("state", generateState())
	return fmt.Sprintf("%s?%s",
		"https://graph.qq.com/oauth2.0/authorize",
		params.Encode(),
	)
}

// Login 执行完整的QQ OAuth登录流程 (对标Java AbstractSocialLoginStrategyImpl.login)
//
// 流程:
//  1. 验证accessToken和openId的合法性 (调用QQ API校验)
//  2. 根据openId查找本地用户记录
//  3. 存在 → 更新最后登录时间，生成Token
//  4. 不存在 → 自动注册新用户(默认角色=USER)，生成Token
//
// 返回: UserInfoDTO(含Token), 错误
func (s *QQOAuthService) Login(ctx context.Context, req *dto.QQLoginVO) (*dto.UserInfoDTO, error) {
	// Step 1: 校验Token有效性 (对标Java checkQQToken)
	if err := s.checkAccessToken(req.AccessToken, req.OpenID); err != nil {
		return nil, fmt.Errorf("QQ Token校验失败: %w", err)
	}

	// Step 2: 获取QQ用户信息 (对标Java getSocialUserInfo)
	qqUser, err := s.getQQUserInfo(req.AccessToken, req.OpenID)
	if err != nil {
		return nil, fmt.Errorf("获取QQ用户信息失败: %w", err)
	}

	// 优先使用QQ空间100x100头像, 其次普通头像
	qqAvatar := qqUser.FigureurlQQ1
	if qqAvatar == "" {
		qqAvatar = qqUser.Figureurl_1
	}
	if qqAvatar == "" {
		qqAvatar = qqUser.Figureurl
	}

	s.logger.Info("QQ OAuth登录",
		"open_id", req.OpenID,
		"nickname", qqUser.Nickname,
	)

	// Step 3: 查找或创建本地用户 (对标Java getUserAuth / saveUserDetail)
	userInfoDTO, err := s.userSvc.FindOrCreateBySocialLogin(
		ctx,
		req.OpenID,
		constant.LoginTypeQQ,
		qqUser.Nickname,
		qqAvatar,
		req.AccessToken,
	)
	if err != nil {
		return nil, fmt.Errorf("用户注册/登录处理失败: %w", err)
	}

	// Step 4: 生成JWT Token（角色从数据库读取，避免空角色导致 RBAC 403 或硬编码越权）
	userDetails := &dto.UserDetailsDTO{
		ID:       userInfoDTO.ID,
		Nickname: userInfoDTO.Nickname,
		Avatar:   userInfoDTO.Avatar,
		Email:    userInfoDTO.Email,
		Roles:    s.userSvc.GetUserRoleNames(ctx, userInfoDTO.ID),
	}
	token, err := s.tokenSvc.CreateToken(userDetails)
	if err != nil {
		return nil, fmt.Errorf("生成Token失败: %w", err)
	}
	userInfoDTO.Token = token

	return userInfoDTO, nil
}

// ===== 内部方法 =====

// checkAccessToken 验证AccessToken+OpenID是否匹配 (对标Java checkQQToken)
func (s *QQOAuthService) checkAccessToken(accessToken, openID string) error {
	// QQ API URL包含占位符，需要替换
	checkURL := strings.ReplaceAll(s.qqCfg.CheckTokenURL, "{access_token}", accessToken)

	resp, err := s.client.Get(checkURL)
	if err != nil {
		return fmt.Errorf("请求QQ API失败: %w, url=%s", err, checkURL)
	}
	defer resp.Body.Close()

	// 读取响应内容
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("读取QQ响应失败: %w", err)
	}

	bodyStr := string(bodyBytes)
	slog.Debug("QQ Token校验原始响应", "response", bodyStr)

	// QQ API返回JSONP格式: callback( {"client_id":"xxx","openid":"xxx"} );
	// 需要提取括号内的JSON部分
	startIdx := strings.Index(bodyStr, "(")
	endIdx := strings.LastIndex(bodyStr, ")")
	
	if startIdx == -1 || endIdx == -1 || startIdx >= endIdx {
		// 如果不是JSONP格式，尝试直接解析JSON
		var result map[string]interface{}
		if err := json.Unmarshal(bodyBytes, &result); err != nil {
			return fmt.Errorf("解析QQ响应失败(JSON/JSONP): %w, response=%s", err, bodyStr)
		}
		
		// 打印完整响应以便调试
		slog.Debug("QQ Token校验解析结果(非JSONP)", "result", result)
		
		// 检查是否有错误信息
		if errMsg, ok := result["error"].(string); ok {
			return fmt.Errorf("QQ API返回错误: %s, error_description=%v", errMsg, result["error_description"])
		}
		
		respOpenID, ok := result["openid"].(string)
		if !ok {
			return fmt.Errorf("OpenID字段不存在或类型错误: expected=string, got=%T, full_result=%v", result["openid"], result)
		}
		if respOpenID != openID {
			return fmt.Errorf("OpenID不匹配: expected=%s, got=%s, client_id=%v", openID, respOpenID, result["client_id"])
		}
		return nil
	}

	// 提取JSON部分
	jsonStr := bodyStr[startIdx+1 : endIdx]
	jsonStr = strings.TrimSpace(jsonStr)

	var result map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		return fmt.Errorf("解析QQ JSON响应失败: %w, json=%s", err, jsonStr)
	}

	// 打印完整响应以便调试
	slog.Debug("QQ Token校验解析结果", "result", result)

	// 检查是否有错误信息
	if errMsg, ok := result["error"].(string); ok {
		return fmt.Errorf("QQ API返回错误: %s, error_description=%v", errMsg, result["error_description"])
	}

	// 检查返回的openId是否与传入的一致
	respOpenID, ok := result["openid"].(string)
	if !ok {
		return fmt.Errorf("OpenID字段不存在或类型错误: expected=string, got=%T, full_result=%v", result["openid"], result)
	}
	if respOpenID != openID {
		return fmt.Errorf("OpenID不匹配: expected=%s, got=%s, client_id=%v", openID, respOpenID, result["client_id"])
	}

	return nil
}

// getQQUserInfo 获取QQ用户信息 (对标Java getSocialUserInfo)
func (s *QQOAuthService) getQQUserInfo(accessToken, openID string) (*dto.QQUserInfoDTO, error) {
	// QQ API URL包含占位符，需要替换
	userInfoURL := s.qqCfg.UserInfoURL
	userInfoURL = strings.ReplaceAll(userInfoURL, "{oauth_consumer_key}", s.qqCfg.AppID)
	userInfoURL = strings.ReplaceAll(userInfoURL, "{openid}", openID)
	userInfoURL = strings.ReplaceAll(userInfoURL, "{access_token}", accessToken)

	resp, err := s.client.Get(userInfoURL)
	if err != nil {
		return nil, fmt.Errorf("请求QQ用户信息API失败: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应内容
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取QQ用户信息响应失败: %w", err)
	}

	bodyStr := string(bodyBytes)
	slog.Debug("QQ用户信息原始响应", "response", bodyStr)

	// QQ API可能返回JSONP格式: callback( {...} );
	// 需要提取括号内的JSON部分
	startIdx := strings.Index(bodyStr, "(")
	endIdx := strings.LastIndex(bodyStr, ")")
	
	var jsonBytes []byte
	if startIdx != -1 && endIdx != -1 && startIdx < endIdx {
		// JSONP格式，提取JSON部分
		jsonStr := bodyStr[startIdx+1 : endIdx]
		jsonStr = strings.TrimSpace(jsonStr)
		jsonBytes = []byte(jsonStr)
	} else {
		// 纯JSON格式
		jsonBytes = bodyBytes
	}

	var qqUser dto.QQUserInfoDTO
	if err := json.Unmarshal(jsonBytes, &qqUser); err != nil {
		return nil, fmt.Errorf("解析QQ用户信息失败: %w, response=%s", err, bodyStr)
	}

	if qqUser.Nickname == "" {
		return nil, fmt.Errorf("QQ用户昵称为空")
	}

	return &qqUser, nil
}

// generateState 生成OAuth state参数防CSRF攻击
func generateState() string {
	return util.GenerateRandomStringSimple(16)
}
