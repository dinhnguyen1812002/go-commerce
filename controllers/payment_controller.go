package controllers

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"ecommerce/config"
	"ecommerce/models"

	"github.com/gin-gonic/gin"
)

type PaymentController struct{}

// VNPay structures
type VNPayRequest struct {
	TxnRef            string `json:"vnp_TxnRef"`
	Amount            int    `json:"vnp_Amount"`
	BankCode          string `json:"vnp_BankCode"`
	BankTranNo        string `json:"vnp_BankTranNo"`
	CardType          string `json:"vnp_CardType"`
	OrderInfo         string `json:"vnp_OrderInfo"`
	PayDate           string `json:"vnp_PayDate"`
	ResponseCode      string `json:"vnp_ResponseCode"`
	TmnCode           string `json:"vnp_TmnCode"`
	TransactionNo     string `json:"vnp_TransactionNo"`
	TransactionStatus string `json:"vnp_TransactionStatus"`
	SecureHash        string `json:"vnp_SecureHash"`
}

// MoMo structures
type MoMoRequest struct {
	PartnerCode string `json:"partnerCode"`
	AccessKey   string `json:"accessKey"`
	RequestId   string `json:"requestId"`
	Amount      int    `json:"amount"`
	OrderId     string `json:"orderId"`
	OrderInfo   string `json:"orderInfo"`
	ReturnUrl   string `json:"returnUrl"`
	NotifyUrl   string `json:"notifyUrl"`
	ExtraData   string `json:"extraData"`
	RequestType string `json:"requestType"`
	Signature   string `json:"signature"`
}

type MoMoResponse struct {
	PartnerCode  string `json:"partnerCode"`
	AccessKey    string `json:"accessKey"`
	RequestId    string `json:"requestId"`
	Amount       int    `json:"amount"`
	OrderId      string `json:"orderId"`
	OrderInfo    string `json:"orderInfo"`
	OrderType    string `json:"orderType"`
	TransId      int64  `json:"transId"`
	PayType      string `json:"payType"`
	Signature    string `json:"signature"`
	Message      string `json:"message"`
	ResponseTime int64  `json:"responseTime"`
	ErrorCode    int    `json:"errorCode"`
	RequestType  string `json:"requestType"`
	ExtraData    string `json:"extraData"`
}

// ZaloPay structures
type ZaloPayRequest struct {
	AppID       int    `json:"app_id"`
	AppUser     string `json:"app_user"`
	AppTime     int64  `json:"app_time"`
	Amount      int    `json:"amount"`
	AppTransID  string `json:"app_trans_id"`
	EmbedData   string `json:"embed_data"`
	Items       string `json:"items"`
	Description string `json:"description"`
	BankCode    string `json:"bank_code"`
	CallbackURL string `json:"callback_url"`
}

type ZaloPayResponse struct {
	ReturnCode       int    `json:"return_code"`
	ReturnMessage    string `json:"return_message"`
	SubReturnCode    int    `json:"sub_return_code"`
	SubReturnMessage string `json:"sub_return_message"`
	OrderTransToken  string `json:"order_trans_token"`
	ZpTransToken     string `json:"zp_trans_token"`
	OrderURL         string `json:"order_url"`
	AppTransID       string `json:"app_trans_id"`
}

func (pay *PaymentController) CreatePayment(c *gin.Context) {
	var req struct {
		OrderID     uint    `json:"order_id" binding:"required"`
		Method      string  `json:"method" binding:"required,oneof=cod vnpay momo zalopay paypal stripe"`
		Amount      float64 `json:"amount" binding:"required"`
		ReturnURL   string  `json:"return_url"`
		CallbackURL string  `json:"callback_url"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Get order
	var order models.Order
	if err := config.DB.First(&order, req.OrderID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Đơn hàng không tồn tại"})
		return
	}

	// Create payment record
	payment := models.Payment{
		OrderID: req.OrderID,
		Method:  req.Method,
		Status:  "pending",
		Amount:  req.Amount,
	}

	if err := config.DB.Create(&payment).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Không thể tạo thanh toán"})
		return
	}

	switch req.Method {
	case "cod":
		pay.handleCOD(payment, order, c)
	case "vnpay":
		pay.handleVNPay(payment, order, req, c)

	case "zalopay":
		pay.handleZaloPay(payment, order, req, c)
	case "paypal":
		pay.handlePayPal(payment, order, req, c)
	case "stripe":
		pay.handleStripe(payment, order, req, c)
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "Phương thức thanh toán không hợp lệ"})
	}
}

func (pay *PaymentController) handleCOD(payment models.Payment, order models.Order, c *gin.Context) {
	// For COD, payment is created but will be processed on delivery
	payment.Status = "pending"
	config.DB.Save(&payment)

	c.JSON(http.StatusOK, gin.H{
		"payment_id":   payment.ID,
		"message":      "Thanh toán khi nhận hàng",
		"redirect_url": "",
	})
}

func (pay *PaymentController) handleVNPay(payment models.Payment, order models.Order, req struct {
	OrderID     uint    `json:"order_id" binding:"required"`
	Method      string  `json:"method" binding:"required,oneof=cod vnpay momo zalopay paypal stripe"`
	Amount      float64 `json:"amount" binding:"required"`
	ReturnURL   string  `json:"return_url"`
	CallbackURL string  `json:"callback_url"`
}, c *gin.Context) {
	// VNPay configuration
	vnpTmnCode := "YOUR_VNPAY_TMN_CODE"
	vnpHashSecret := "YOUR_VNPAY_HASH_SECRET"
	vnpUrl := "https://sandbox.vnpayment.vn/paymentv2/vpcpay.html"

	// Create VNPay payment URL
	txnRef := fmt.Sprintf("%d_%d", order.ID, payment.ID)
	amount := int(req.Amount * 100) // VNPay requires amount in VND * 100

	params := url.Values{}
	params.Set("vnp_Version", "2.1.0")
	params.Set("vnp_Command", "pay")
	params.Set("vnp_TmnCode", vnpTmnCode)
	params.Set("vnp_Amount", strconv.Itoa(amount))
	params.Set("vnp_CurrCode", "VND")
	params.Set("vnp_TxnRef", txnRef)
	params.Set("vnp_OrderInfo", "Thanh toan don hang #"+order.OrderNumber)
	params.Set("vnp_OrderType", "billpayment")
	params.Set("vnp_Locale", "vn")
	params.Set("vnp_ReturnUrl", req.ReturnURL)
	params.Set("vnp_IpAddr", c.ClientIP())
	params.Set("vnp_CreateDate", time.Now().Format("20060102150405"))

	// Generate secure hash
	hashData := strings.Join([]string{
		params.Get("vnp_Version"),
		params.Get("vnp_Command"),
		params.Get("vnp_TmnCode"),
		params.Get("vnp_Amount"),
		params.Get("vnp_CurrCode"),
		params.Get("vnp_TxnRef"),
		params.Get("vnp_OrderInfo"),
		params.Get("vnp_OrderType"),
		params.Get("vnp_Locale"),
		params.Get("vnp_ReturnUrl"),
		params.Get("vnp_IpAddr"),
		params.Get("vnp_CreateDate"),
	}, "&")

	h := hmac.New(sha256.New, []byte(vnpHashSecret))
	h.Write([]byte(hashData))
	secureHash := hex.EncodeToString(h.Sum(nil))

	params.Set("vnp_SecureHash", secureHash)
	paymentURL := vnpUrl + "?" + params.Encode()

	payment.TransactionID = txnRef
	payment.GatewayData = hashData
	config.DB.Save(&payment)

	c.JSON(http.StatusOK, gin.H{
		"payment_id":   payment.ID,
		"redirect_url": paymentURL,
	})
}

func (pay *PaymentController) handleZaloPay(payment models.Payment, order models.Order, req struct {
	OrderID     uint    `json:"order_id" binding:"required"`
	Method      string  `json:"method" binding:"required,oneof=cod vnpay momo zalopay paypal stripe"`
	Amount      float64 `json:"amount" binding:"required"`
	ReturnURL   string  `json:"return_url"`
	CallbackURL string  `json:"callback_url"`
}, c *gin.Context) {
	// ZaloPay configuration
	appID := 2553 // Test app ID
	key1 := "YOUR_ZALOPAY_KEY1"
	// zaloPayUrl := "https://sandbox.zalopay.com.vn/v001/tpe/createorder"

	appTransID := fmt.Sprintf("%d%02d%02d%02d%02d%02d%d",
		time.Now().Year(), time.Now().Month(), time.Now().Day(),
		time.Now().Hour(), time.Now().Minute(), time.Now().Second(), order.ID)

	amount := int(req.Amount)
	embedData := "{}"
	items := "[]"

	// Create signature
	data := fmt.Sprintf("%s|%s|%s|%d|%s|%s|%s|%d",
		strconv.Itoa(appID), appTransID, embedData, amount, items,
		order.OrderNumber, strconv.FormatInt(time.Now().Unix()*1000, 10), amount)

	h := hmac.New(sha256.New, []byte(key1))
	h.Write([]byte(data))
	// signature := hex.EncodeToString(h.Sum(nil))

	// zaloReq := ZaloPayRequest{
	// 	AppID:       appID,
	// 	AppUser:     "user123",
	// 	AppTime:     time.Now().Unix() * 1000,
	// 	Amount:      amount,
	// 	AppTransID:  appTransID,
	// 	EmbedData:   embedData,
	// 	Items:       items,
	// 	Description: "Thanh toan don hang #" + order.OrderNumber,
	// 	BankCode:    "",
	// 	CallbackURL: req.CallbackURL,
	// }

	// Store request data
	payment.TransactionID = appTransID
	payment.GatewayData = data
	config.DB.Save(&payment)

	// In a real implementation, you would make an HTTP request to ZaloPay API
	c.JSON(http.StatusOK, gin.H{
		"payment_id":   payment.ID,
		"redirect_url": "https://sandbox.zalopay.com.vn/v001/tpe/createorder?app_trans_id=" + appTransID,
	})
}

func (pay *PaymentController) handlePayPal(payment models.Payment, order models.Order, req struct {
	OrderID     uint    `json:"order_id" binding:"required"`
	Method      string  `json:"method" binding:"required,oneof=cod vnpay momo zalopay paypal stripe"`
	Amount      float64 `json:"amount" binding:"required"`
	ReturnURL   string  `json:"return_url"`
	CallbackURL string  `json:"callback_url"`
}, c *gin.Context) {
	// PayPal configuration
	// paypalUrl := "https://api.sandbox.paypal.com/v1/payments/payment"

	// Create PayPal payment
	paypalReq := map[string]interface{}{
		"intent": "sale",
		"payer": map[string]interface{}{
			"payment_method": "paypal",
		},
		"transactions": []map[string]interface{}{
			{
				"amount": map[string]interface{}{
					"total":    fmt.Sprintf("%.2f", req.Amount),
					"currency": "USD",
				},
				"description": "Thanh toan don hang #" + order.OrderNumber,
			},
		},
		"redirect_urls": map[string]interface{}{
			"return_url": req.ReturnURL,
			"cancel_url": req.ReturnURL,
		},
	}

	// Store request data
	gatewayData, err := json.Marshal(paypalReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to marshal gateway data"})
		return
	}
	payment.GatewayData = string(gatewayData)
	config.DB.Save(&payment)

	// In a real implementation, you would make an HTTP request to PayPal API
	c.JSON(http.StatusOK, gin.H{
		"payment_id":   payment.ID,
		"redirect_url": "https://www.sandbox.paypal.com/cgi-bin/webscr?cmd=_express-checkout&token=EC-TEST123",
	})
}

func (pay *PaymentController) handleStripe(payment models.Payment, order models.Order, req struct {
	OrderID     uint    `json:"order_id" binding:"required"`
	Method      string  `json:"method" binding:"required,oneof=cod vnpay momo zalopay paypal stripe"`
	Amount      float64 `json:"amount" binding:"required"`
	ReturnURL   string  `json:"return_url"`
	CallbackURL string  `json:"callback_url"`
}, c *gin.Context) {
	// Stripe configuration
	// stripeUrl := "https://api.stripe.com/v1/checkout/sessions"

	// Create Stripe checkout session
	stripeReq := map[string]interface{}{
		"payment_method_types": []string{"card"},
		"line_items": []map[string]interface{}{
			{
				"price_data": map[string]interface{}{
					"currency":    "usd",
					"unit_amount": int(req.Amount * 100), // Amount in cents
					"product_data": map[string]interface{}{
						"name": "Đơn hàng #" + order.OrderNumber,
					},
				},
				"quantity": 1,
			},
		},
		"mode":        "payment",
		"success_url": req.ReturnURL + "?session_id={CHECKOUT_SESSION_ID}",
		"cancel_url":  req.ReturnURL,
	}

	// Store request data
	gatewayData, err := json.Marshal(stripeReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to marshal gateway data"})
		return
	}
	payment.GatewayData = string(gatewayData)
	config.DB.Save(&payment)

	// In a real implementation, you would make an HTTP request to Stripe API
	c.JSON(http.StatusOK, gin.H{
		"payment_id":   payment.ID,
		"redirect_url": "https://checkout.stripe.com/pay/cs_test_a1b2c3d4",
	})
}

// Callback handlers
func (pay *PaymentController) VNPayCallback(c *gin.Context) {
	// vnpTmnCode := "YOUR_VNPAY_TMN_CODE"
	vnpHashSecret := "YOUR_VNPAY_HASH_SECRET"

	// Parse VNPay response
	var vnpReq VNPayRequest
	if err := c.ShouldBind(&vnpReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	// Verify signature
	params := c.Request.URL.Query()
	hashData := ""
	for k, v := range params {
		if k != "vnp_SecureHash" && k != "vnp_SecureHashType" {
			if hashData != "" {
				hashData += "&"
			}
			hashData += fmt.Sprintf("%s=%s", k, v[0])
		}
	}

	h := hmac.New(sha256.New, []byte(vnpHashSecret))
	h.Write([]byte(hashData))
	secureHash := hex.EncodeToString(h.Sum(nil))

	if secureHash != vnpReq.SecureHash {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid signature"})
		return
	}

	// Find payment
	var payment models.Payment
	if err := config.DB.Where("transaction_id = ?", vnpReq.TxnRef).First(&payment).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Payment not found"})
		return
	}

	// Update payment status
	if vnpReq.ResponseCode == "00" {
		payment.Status = "success"
		payment.ProcessedAt = &[]time.Time{time.Now()}[0]
	} else {
		payment.Status = "failed"
		payment.FailedReason = "Payment failed with code: " + vnpReq.ResponseCode
	}

	config.DB.Save(&payment)

	// Update order status
	if payment.Status == "success" {
		pay.updateOrderPaymentStatus(payment.OrderID, "paid")
	}

	c.JSON(http.StatusOK, gin.H{"status": "success"})
}

func (pay *PaymentController) MoMoCallback(c *gin.Context) {
	var momoResp MoMoResponse
	if err := c.ShouldBindJSON(&momoResp); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	// Verify signature (implementation needed)

	// Find payment
	var payment models.Payment
	if err := config.DB.Where("transaction_id = ?", momoResp.RequestId).First(&payment).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Payment not found"})
		return
	}

	// Update payment status
	if momoResp.ErrorCode == 0 {
		payment.Status = "success"
		payment.ProcessedAt = &[]time.Time{time.Now()}[0]
	} else {
		payment.Status = "failed"
		payment.FailedReason = momoResp.Message
	}

	config.DB.Save(&payment)

	// Update order status
	if payment.Status == "success" {
		pay.updateOrderPaymentStatus(payment.OrderID, "paid")
	}

	c.JSON(http.StatusOK, gin.H{"status": "success"})
}

func (pay *PaymentController) ZaloPayCallback(c *gin.Context) {
	var zaloResp ZaloPayResponse
	if err := c.ShouldBindJSON(&zaloResp); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	// Find payment
	var payment models.Payment
	if err := config.DB.Where("transaction_id = ?", zaloResp.AppTransID).First(&payment).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Payment not found"})
		return
	}

	// Update payment status
	if zaloResp.ReturnCode == 1 {
		payment.Status = "success"
		payment.ProcessedAt = &[]time.Time{time.Now()}[0]
	} else {
		payment.Status = "failed"
		payment.FailedReason = zaloResp.ReturnMessage
	}

	config.DB.Save(&payment)

	// Update order status
	if payment.Status == "success" {
		pay.updateOrderPaymentStatus(payment.OrderID, "paid")
	}

	c.JSON(http.StatusOK, gin.H{"status": "success"})
}

func (pay *PaymentController) GetPaymentStatus(c *gin.Context) {
	paymentID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID không hợp lệ"})
		return
	}

	var payment models.Payment
	if err := config.DB.Preload("Order").First(&payment, paymentID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Không tìm thấy thanh toán"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"payment": payment})
}

func (pay *PaymentController) updateOrderPaymentStatus(orderID uint, status string) {
	var order models.Order
	config.DB.First(&order, orderID)

	order.PaymentStatus = status
	if status == "paid" {
		order.Status = "processing"
		now := time.Now()
		order.PaidAt = &now
	}

	config.DB.Save(&order)
}
