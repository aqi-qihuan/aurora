package email

import (
	"mime"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestEncodeRFC2047_ASCII(t *testing.T) {
	in := "[Aurora] Test Subject 123"
	if got := encodeRFC2047(in); got != in {
		t.Errorf("ASCII subject should remain unchanged, got %q", got)
	}
}

func TestEncodeRFC2047_ChineseAndEmoji(t *testing.T) {
	cases := []string{
		"[Aurora] 📝 文章订阅：LangChain 入门教程",
		"[Aurora] 邮箱验证码 - 请勿泄露给他人",
		"评论通知 - 测试文章标题：SpringBoot 与 Redis 实战",
		"@提醒",
	}
	dec := mime.WordDecoder{}
	for _, c := range cases {
		enc := encodeRFC2047(c)
		if strings.ContainsAny(enc, "\r\n") {
			t.Errorf("encoded header must not contain CRLF: %q", enc)
		}
		decoded, err := dec.DecodeHeader(enc)
		if err != nil {
			t.Fatalf("DecodeHeader(%q) error: %v", enc, err)
		}
		if decoded != c {
			t.Errorf("round trip mismatch: want %q, got %q", c, decoded)
		}
		for _, word := range strings.Split(enc, " ") {
			if len(word) > 76 {
				t.Errorf("encoded-word length %d exceeds RFC 2047 limit 76: %q", len(word), word)
			}
			if !strings.HasPrefix(word, "=?UTF-8?B?") || !strings.HasSuffix(word, "?=") {
				t.Errorf("non-ASCII header not RFC 2047 encoded-word: %q", word)
			}
		}
	}
}

func TestEncodeRFC2047_StripsCRLFAndLongSubject(t *testing.T) {
	in := "正常标题\r\nBcc: attacker@example.com"
	enc := encodeRFC2047(in)
	if strings.ContainsAny(enc, "\r\n") {
		t.Fatalf("CRLF not stripped: %q", enc)
	}

	long := strings.Repeat("加密文章📌标题", 80)
	longEnc := encodeRFC2047(long)
	dec := mime.WordDecoder{}
	decoded, err := dec.DecodeHeader(longEnc)
	if err != nil || decoded != long {
		t.Fatalf("long subject round trip failed: err=%v len=%d", err, len(decoded))
	}
	if !utf8.ValidString(longEnc) {
		t.Fatal("encoded header should be valid ASCII/UTF-8")
	}
	for _, w := range strings.Split(longEnc, " ") {
		if len(w) > 76 {
			t.Errorf("long subject encoded-word exceeds 76 chars: %d", len(w))
		}
	}
}

func TestVerificationCodeTemplateRendering(t *testing.T) {
	body, err := renderTemplate(verificationCodeTmpl, VerificationCodeData{Code: "123456", ExpireMin: 5})
	if err != nil {
		t.Fatalf("render error: %v", err)
	}
	if strings.Contains(body, "%!") || strings.Contains(body, "Duration") {
		t.Errorf("template contains format error placeholder: %s", body)
	}
	if !strings.Contains(body, "<strong>5 分钟</strong>") || !strings.Contains(body, "123456") {
		t.Errorf("expected expiry 5 minutes and code in body, got: %s", body)
	}
}
