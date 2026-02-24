package main

import "github.com/xpzouying/xiaohongshu-mcp/xiaohongshu"

// HTTP API 响应类型

// ErrorResponse 错误响应
type ErrorResponse struct {
	Error   string `json:"error"`
	Code    string `json:"code"`
	Details any    `json:"details,omitempty"`
}

// SuccessResponse 成功响应
type SuccessResponse struct {
	Success bool   `json:"success"`
	Data    any    `json:"data"`
	Message string `json:"message,omitempty"`
}

// MCP 相关类型（用于内部转换）

// MCPToolResult MCP 工具结果（内部使用）
type MCPToolResult struct {
	Content []MCPContent `json:"content"`
	IsError bool         `json:"isError,omitempty"`
}

// MCPContent MCP 内容（内部使用）
type MCPContent struct {
	Type     string `json:"type"`
	Text     string `json:"text"`
	MimeType string `json:"mimeType"`
	Data     string `json:"data"`
}

// FeedDetailRequest Feed详情请求
type FeedDetailRequest struct {
	FeedID    string `json:"feed_id" binding:"required"`
	XsecToken string `json:"xsec_token" binding:"required"`
	AccountID string `json:"account_id,omitempty"`
}

type SearchFeedsRequest struct {
	Keyword   string                     `json:"keyword" binding:"required"`
	Filters   []xiaohongshu.FilterOption `json:"filters" binding:"required"`
	AccountID string                     `json:"account_id,omitempty"`
}

// FeedDetailResponse Feed详情响应
type FeedDetailResponse struct {
	FeedID string `json:"feed_id"`
	Data   any    `json:"data"`
}

// PostCommentRequest 发表评论请求
type PostCommentRequest struct {
	FeedID    string `json:"feed_id" binding:"required"`
	XsecToken string `json:"xsec_token" binding:"required"`
	Content   string `json:"content" binding:"required"`
	AccountID string `json:"account_id,omitempty"`
}

// PostCommentResponse 发表评论响应
type PostCommentResponse struct {
	FeedID  string `json:"feed_id"`
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// UserProfileRequest 用户主页请求
type UserProfileRequest struct {
	UserID    string `json:"user_id" binding:"required"`
	XsecToken string `json:"xsec_token" binding:"required"`
	AccountID string `json:"account_id,omitempty"`
}

// ActionResult 通用动作响应（点赞/收藏等）
type ActionResult struct {
	FeedID  string `json:"feed_id"`
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// 账号管理相关请求和响应结构体

// AccountRequest 账号请求
type AccountRequest struct {
	AccountID string `json:"account_id" binding:"required"`
	Name      string `json:"name,omitempty"`
}

// AccountListResponse 账号列表响应
type AccountListResponse struct {
	Accounts []string `json:"accounts"`
}

// DefaultAccountRequest 默认账号请求
type DefaultAccountRequest struct {
	AccountID string `json:"account_id" binding:"required"`
}

// DefaultAccountResponse 默认账号响应
type DefaultAccountResponse struct {
	DefaultAccount string `json:"default_account"`
}

// LoginRequest 登录请求
type LoginRequest struct {
	AccountID string `json:"account_id,omitempty"`
}


