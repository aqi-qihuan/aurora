package email

import (
	"bytes"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"html/template"
	"log/slog"
	"net/smtp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/aurora-go/aurora/internal/config"
)

// EmailService 邮件发送服务（对标 Java 版 EmailUtils + 邮件模板）
type EmailService struct {
	auth    smtp.Auth
	addr    string
	from    string
	cfg     *config.EmailConfig
}

var emailService *EmailService

// GetEmailService 获取邮件服务实例（供外部注入）
func GetEmailService() *EmailService {
	return emailService
}

// InitEmailService 初始化邮件服务（延迟初始化，按需连接）
func InitEmailService(cfg *config.EmailConfig) {
	if !cfg.Enabled {
		slog.Info("Email service disabled, skipping initialization")
		return
	}

	emailService = &EmailService{
		auth: smtp.PlainAuth("", cfg.Username, cfg.Password, cfg.Host),
		addr: fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		from:  fmt.Sprintf("%s<%s>", cfg.FromName, cfg.Username),
		cfg:   cfg,
	}

	slog.Info("Email service initialized",
		"host", cfg.Host,
		"from", emailService.from,
		"ssl", cfg.IsSSL,
	)
}

// SendCommentNotification 发送评论通知邮件
// 对标 Java 版 EmailConsumer: 评论邮件异步通知
func (s *EmailService) SendCommentNotification(toEmail string, subject string, data CommentNotifyData) error {
	if s == nil || !s.cfg.Enabled {
		return fmt.Errorf("email service not enabled")
	}

	body, err := renderTemplate(commentNotifyTmpl, data)
	if err != nil {
		return err
	}

	return s.send(toEmail, "[Aurora] "+subject, body)
}

// SendSubscribeNotification 发送文章订阅通知邮件
// 对标 Java 版 SubscribeConsumer: 新文章订阅推送
func (s *EmailService) SendSubscribeNotification(toEmail string, subject string, data SubscribeNotifyData) error {
	if s == nil || !s.cfg.Enabled {
		return fmt.Errorf("email service not enabled")
	}

	body, err := renderTemplate(subscribeNotifyTmpl, data)
	if err != nil {
		return err
	}

	return s.send(toEmail, "[Aurora] "+subject, body)
}

// SendVerificationCode 发送验证码邮件（注册/OAuth绑定邮箱）
func (s *EmailService) SendVerificationCode(toEmail string, code string) error {
	if s == nil || !s.cfg.Enabled {
		return fmt.Errorf("email service not enabled")
	}

	data := VerificationCodeData{
		Code:      code,
		ExpireMin: time.Duration(s.cfg.VerifyCodeExpire) * time.Minute,
	}
	body, err := renderTemplate(verificationCodeTmpl, data)
	if err != nil {
		return err
	}

	return s.send(toEmail, "[Aurora] 邮箱验证码 - 请勿泄露给他人", body)
}

// encodeRFC2047 按 RFC 2047 对非 ASCII 邮件头做 Base64 编码，避免中文/emoji 主题在邮件客户端中乱码
// 同时将 CRLF/控制换行剔除以防邮件头注入；超长标题拆分为多个 <=76 字符的 encoded-word
func encodeRFC2047(s string) string {
	s = strings.TrimSpace(strings.Map(func(r rune) rune {
		if r == '\r' || r == '\n' || r == 0 {
			return -1
		}
		return r
	}, s))
	asciiOnly := true
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x7F || s[i] < 0x20 {
			asciiOnly = false
			break
		}
	}
	if asciiOnly {
		return s
	}

	const maxRawBytes = 30 // base64 后 40 字符 + 包装 12 字符 = 52 字符，满足 <=76 限制
	var parts []string
	buf := make([]byte, 0, maxRawBytes)
	flush := func() {
		if len(buf) > 0 {
			parts = append(parts, "=?UTF-8?B?"+base64.StdEncoding.EncodeToString(buf)+"?=")
			buf = buf[:0]
		}
	}
	for i := 0; i < len(s); {
		_, w := utf8.DecodeRuneInString(s[i:])
		if len(buf)+w > maxRawBytes {
			flush()
		}
		buf = append(buf, s[i:i+w]...)
		i += w
	}
	flush()
	return strings.Join(parts, " ")
}

// send 底层SMTP发送方法
// 对标 Java Spring Mail: 支持 SSL（端口465）和 STARTTLS（端口587/25）
func (s *EmailService) send(toEmail string, subject string, htmlBody string) error {
	from := s.from
	if at := strings.LastIndex(from, "<"); at > 0 {
		// 对发件人显示名称做 RFC 2047 编码（若含非 ASCII），邮箱地址保持不变
		name := strings.TrimSpace(from[:at])
		addr := from[at:]
		from = encodeRFC2047(name) + addr
	}

	headers := []string{
		"From: " + from,
		"To: " + toEmail,
		"Subject: " + encodeRFC2047(subject),
		"MIME-Version: 1.0",
		`Content-Type: text/html; charset="UTF-8"`,
		"Content-Transfer-Encoding: 8bit",
		"Date: " + time.Now().Format("Mon, 02 Jan 2006 15:04:05 -0700"),
	}

	var msg bytes.Buffer
	for _, h := range headers {
		msg.WriteString(h)
		msg.WriteString("\r\n")
	}
	msg.WriteString("\r\n") // header/body分隔符
	msg.WriteString(htmlBody)

	var err error
	if s.cfg.IsSSL {
		// 端口465：隐式SSL连接（对标Java SSLSocketFactory）
		err = s.sendWithSSL(toEmail, msg.Bytes())
	} else {
		// 端口587/25：STARTTLS（标准库支持）
		err = smtp.SendMail(s.addr, s.auth, s.cfg.Username, []string{toEmail}, msg.Bytes())
	}

	if err != nil {
		slog.Error("Failed to send email",
			"to", toEmail,
			"subject", subject,
			"error", err,
		)
		return err
	}

	slog.Info("Email sent successfully", "to", toEmail, "subject", subject)
	return nil
}

// sendWithSSL 通过SSL连接发送邮件（端口465）
// 对标 Java: mail.smtp.socketFactory.class=javax.net.ssl.SSLSocketFactory
func (s *EmailService) sendWithSSL(toEmail string, msgBytes []byte) error {
	// 1. 建立SSL/TLS连接
	tlsConfig := &tls.Config{
		ServerName: s.cfg.Host, // SNI 验证
	}

	conn, err := tls.Dial("tcp", s.addr, tlsConfig)
	if err != nil {
		return fmt.Errorf("SSL dial failed: %w", err)
	}
	defer conn.Close()

	// 2. 创建SMTP客户端
	client, err := smtp.NewClient(conn, s.cfg.Host)
	if err != nil {
		return fmt.Errorf("SMTP client failed: %w", err)
	}
	defer client.Close()

	// 3. 认证
	if err := client.Auth(s.auth); err != nil {
		return fmt.Errorf("SMTP auth failed: %w", err)
	}

	// 4. 设置发件人
	if err := client.Mail(s.cfg.Username); err != nil {
		return fmt.Errorf("SMTP mail from failed: %w", err)
	}

	// 5. 设置收件人
	if err := client.Rcpt(toEmail); err != nil {
		return fmt.Errorf("SMTP rcpt to failed: %w", err)
	}

	// 6. 发送邮件内容
	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("SMTP data failed: %w", err)
	}
	_, err = w.Write(msgBytes)
	if err != nil {
		return fmt.Errorf("SMTP write failed: %w", err)
	}
	err = w.Close()
	if err != nil {
		return fmt.Errorf("SMTP data close failed: %w", err)
	}

	// 7. 退出
	return client.Quit()
}

// renderTemplate 渲染HTML邮件模板
func renderTemplate(tmplStr string, data interface{}) (string, error) {
	tmpl, err := template.New("email").Parse(tmplStr)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// ==================== 数据结构定义 ====================

// CommentNotifyData 评论通知数据
type CommentNotifyData struct {
	Nickname       string // 评论者昵称
	ArticleTitle   string // 被评论的文章标题
	Content        string // 评论内容摘要
	ArticleURL     string // 文章链接
	SiteName       string // 站点名称
	CurrentYear    int    // 年份
}

// SubscribeNotifyData 订阅通知数据
type SubscribeNotifyData struct {
	ArticleTitle   string // 新文章标题
	ArticleSummary string // 文章摘要
	ArticleURL     string // 文章链接
	SiteName       string // 站点名称
	UnsubscribeURL string // 取消订阅链接
	CurrentYear    int
}

// VerificationCodeData 验证码数据
type VerificationCodeData struct {
	Code      string
	ExpireMin time.Duration
}

// ==================== HTML 邮件模板 ====================
// 对标 Java 版 resources/email/ 目录下的 .ftl 模板

const commentNotifyTmpl = `
<!DOCTYPE html><html><head><meta charset="UTF-8"><style>
body{font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;background:#f5f7fa;color:#333;margin:0;padding:20px}.container{max-width:600px;margin:0 auto;background:#fff;border-radius:8px;overflow:hidden;box-shadow:0 2px 12px rgba(0,0,0,.08)}.header{background:linear-gradient(135deg,#667eea,#764ba2);padding:30px;text-align:center}.header h1{color:#fff;margin:0;font-size:22px}.content{padding:30px}.comment-card{background:#f8f9fc;border-left:4px solid #667eea;padding:16px;margin:20px 0;border-radius:0 4px 4px 0}.comment-card .author{font-weight:600;color:#667eea;font-size:14px}.comment-card .text{margin-top:8px;line-height:1.6;color:#555}.btn{display:inline-block;background:linear-gradient(135deg,#667eea,#764ba2);color:#fff;padding:12px 28px;border-radius:25px;text-decoration:none;font-weight:500;margin-top:20px}.footer{text-align:center;padding:20px;color:#999;font-size:12px;border-top:1px solid #eee}
</style></head><body><div class="container"><div class="header"><h1>{{.SiteName}} - 新评论通知</h1></div><div class="content"><p>您好，您的文章收到了新评论：</p><div class="comment-card"><div class="author">{{.Nickname}}</div><div class="text">{{.Content}}</div></div><p>文章标题：<strong>{{.ArticleTitle}}</strong></p><a href="{{.ArticleURL}}" class="btn">查看完整评论</a></div><div class="footer"><p>&copy; {{.CurrentYear}} {{.SiteName}} · 此邮件由系统自动发送</p></div></div></body></html>`

const subscribeNotifyTmpl = `
<!DOCTYPE html><html><head><meta charset="UTF-8"><style>
body{font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;background:#f5f7fa;color:#333;margin:0;padding:20px}.container{max-width:600px;margin:0 auto;background:#fff;border-radius:8px;overflow:hidden;box-shadow:0 2px 12px rgba(0,0,0,.08)}.header{background:linear-gradient(135deg,#11998e,#38ef7d);padding:30px;text-align:center}.header h1{color:#fff;margin:0;font-size:22px}.content{padding:30px}.article-title{font-size:18px;font-weight:600;color:#333;margin-bottom:12px}.article-summary{line-height:1.6;color:#666;background:#f8f9fc;padding:16px;border-radius:6px;margin:16px 0}.btn{display:inline-block;background:linear-gradient(135deg,#11998e,#38ef7d);color:#fff;padding:12px 28px;border-radius:25px;text-decoration:none;font-weight:500;margin-top:12px}.footer{text-align:center;padding:20px;color:#999;font-size:12px;border-top:1px solid #eee}
</style></head><body><div class="container"><div class="header"><h1>{{.SiteName}} - 新文章发布</h1></div><div class="content"><p>您好！您订阅的博客发布了新文章：</p><div class="article-title">{{.ArticleTitle}}</div><div class="article-summary">{{.ArticleSummary}}</div><a href="{{.ArticleURL}}" class="btn">阅读全文</a><br><a href="{{.UnsubscribeURL}}" style="font-size:12px;color:#999;margin-top:20px;display:inline-block">取消订阅</a></div><div class="footer"><p>&copy; {{.CurrentYear}} {{.SiteName}} · 此邮件由系统自动发送</p></div></div></body></html>`

const verificationCodeTmpl = `
<!DOCTYPE html><html><head><meta charset="UTF-8"><style>
body{font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;background:#f5f7fa;color:#333;margin:0;padding:20px;display:flex;align-items:center;justify-content:center;min-height:100vh}.container{max-width:480px;background:#fff;border-radius:12px;overflow:hidden;box-shadow:0 4px 24px rgba(0,0,0,.1)}.header{background:linear-gradient(135deg,#f093fb,#f5576c);padding:40px;text-align:center}.code{font-size:36px;font-weight:700;letter-spacing:8px;color:#fff;text-shadow:0 2px 8px rgba(0,0,0,.15)}.content{padding:40px;text-align:center}.expire-notice{color:#999;font-size:13px;margin-top:16px}
</style></head><body><div class="container"><div class="header"><div class="code">{{.Code}}</div></div><div class="content"><p style="font-size:16px;color:#333">您的验证码如上所示</p><p style="color:#666">验证码将在 <strong>{{printf "%.0f" .ExpireMin}} 分钟</strong>后过期</p><p class="expire-notice">如果这不是您的操作，请忽略此邮件</p></div></div></body></html>`
