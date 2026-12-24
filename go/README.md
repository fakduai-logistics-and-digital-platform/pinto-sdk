# pinto-sdk-go

Official Go SDK for **Pinto Developer Platform & Pinto SSO (OAuth 2.0 + PKCE)**.

**Zero Third-Party Dependencies** — ใช้เฉพาะ Go Standard Library เท่านั้น

---

## 📦 Installation

```bash
go get github.com/fakduai-logistics-and-digital-platform/pinto-sdk/go
```

---

## 🚀 Quickstart

### 1. Initialize Client

```go
import pinto "github.com/fakduai-logistics-and-digital-platform/pinto-sdk/go"

client, err := pinto.New(pinto.Config{
    ClientID:     "pinto-app_xxxxxxxxxxxx",
    ClientSecret: "optional_secret_here",
    RedirectURI:  "http://localhost:8080/auth/callback",
    // Environment: pinto.EnvironmentDevelopment, // ใช้ host ฝั่ง dev ทั้ง SSO และ Developer Portal
})
```

---

### 2. Login & Generate Auth URL with PKCE

```go
// 1. Endpoint: /auth/login
e.GET("/auth/login", func(c echo.Context) error {
    res, err := client.GetAuthURL()
    if err != nil {
        return err
    }

    // เก็บ res.CodeVerifier คู่กับ res.State ลงใน Session หรือ Redis
    session.Set("verifier_"+res.State, res.CodeVerifier)

    return c.JSON(http.StatusOK, map[string]string{"url": res.URL})
})
```

---

### 3. Handle Callback & Exchange Token

```go
// 2. Endpoint: /auth/callback
e.GET("/auth/callback", func(c echo.Context) error {
    code := c.QueryParam("code")
    state := c.QueryParam("state")

    // ดึง CodeVerifier ที่เก็บไว้ตาม State
    verifier := session.Get("verifier_" + state)

    // แลก Token ด้วย PKCE
    tokenResp, err := client.ExchangeCode(c.Request().Context(), code, verifier)
    if err != nil {
        return c.String(http.StatusBadRequest, "Login failed: " + err.Error())
    }

    // ดึงข้อมูล User Profile
    user, err := client.GetUserProfile(c.Request().Context(), tokenResp.AccessToken)
    if err != nil {
        return err
    }

    // เก็บ user ใน Session หรือออก Cookie
    return c.JSON(http.StatusOK, user)
})
```

---

### 4. Pinto Bot Webhook Handler

```go
e.POST("/webhook", func(c echo.Context) error {
    // 1. ตรวจสอบ Secret จาก Header X-Pinto-Secret
    headerSecret := c.Request().Header.Get("X-Pinto-Secret")
    if !pinto.VerifyWebhookSecret(headerSecret, "YOUR_WEBHOOK_SECRET") {
        return c.String(http.StatusUnauthorized, "Unauthorized")
    }

    // 2. Parse Event
    event, err := pinto.ParseWebhookEvent(c.Request())
    if err != nil {
        return c.String(http.StatusBadRequest, "Invalid payload")
    }

    if event.Event == "message.created" {
        // 3. ตอบกลับข้อความทันที
        reply := pinto.NewReplyResponse("สวัสดีครับคุณ " + event.Sender.Name + "!")
        return c.JSON(http.StatusOK, reply)
    }

    return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
})
```

---

### 5. Mini App Lookup

```go
app, err := client.GetMiniApp(ctx, "") // "" = ใช้ ClientID หรือส่ง app ID อื่นก็ได้
if err != nil {
    return err
}
fmt.Println(app.Name, app.Scopes, app.IsActive)
```

> ⚠️ ตอนนี้ lookup ใช้ได้เฉพาะ `development` ฝั่ง production ยังไม่เปิด API นี้ และจะได้ error กลับมา

---

## 🌐 Environment

```go
client, err := pinto.New(pinto.Config{
    ClientID:    "pinto-app_xxxxxxxxxxxx",
    RedirectURI: "http://localhost:8080/auth/callback",
    Environment: pinto.EnvironmentDevelopment,
})
```

| Environment | SSO | Developer Portal API |
|---|---|---|
| `production` (ค่าเริ่มต้น) | `https://api.pinto-app.com` | `https://developers.pinto-app.com` |
| `development` | `https://api-dev.pinto-app.com` | `https://developers-pinto-backend.pinto-thai.workers.dev` |

ถ้าต้องการเปลี่ยนแค่ host เดียว ใช้ `SSOBaseURL` หรือ `APIBaseURL` ซึ่งจะทับค่าจาก `Environment`

---

## ⬆️ อัปเดตจาก v0.1.0 เป็น v0.2.0

```bash
go get github.com/fakduai-logistics-and-digital-platform/pinto-sdk/go@v0.2.0
```

โค้ดเดิมใช้ต่อได้โดยไม่ต้องแก้

- เพิ่ม `Config.Environment` และ `Config.APIBaseURL`
- เพิ่ม `client.GetMiniApp()` ซึ่งคืนค่าเป็น `*MiniAppRegistration`

---

## 📄 License

MIT © Pinto App
