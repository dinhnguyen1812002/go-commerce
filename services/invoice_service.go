package services

import (
	"bytes"
	"ecommerce/config"
	"ecommerce/models"
	"fmt"
	"log"
	"time"
	"unicode/utf8"

	"github.com/jung-kurt/gofpdf"
)

type InvoiceService struct{}

func NewInvoiceService() *InvoiceService {
	return &InvoiceService{}
}

// GenerateInvoicePDF tạo PDF hóa đơn từ đơn hàng
func (s *InvoiceService) GenerateInvoicePDF(order models.Order) ([]byte, error) {
	// Khởi tạo PDF với Unicode support
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.AddPage()

	// Thử add font UTF-8 DejaVu (hỗ trợ tiếng Việt đầy đủ)
	pdf.AddUTF8Font("DejaVu", "", "static/font/DejaVuSans.ttf")
	pdf.AddUTF8Font("DejaVu", "B", "static/font/DejaVuSans-Bold.ttf")

	// Kiểm tra lỗi sau khi add font
	if pdf.Error() != nil {
		log.Printf("Warning: Could not load DejaVu font: %v. Using default font.", pdf.Error())
		// Clear error và dùng font mặc định
		pdf.ClearError()
		pdf.SetFont("Arial", "", 11)
	} else {
		pdf.SetFont("DejaVu", "", 11)
	}

	// Header - Company Info
	s.addHeader(pdf, order)

	pdf.Ln(5)

	// Invoice Title
	s.addInvoiceTitle(pdf, order)

	pdf.Ln(5)

	// Customer & Shipping Info
	s.addCustomerInfo(pdf, order)

	pdf.Ln(3)

	// Items Table
	s.addItemsTable(pdf, order)

	pdf.Ln(3)

	// Summary
	s.addSummary(pdf, order)

	pdf.Ln(3)

	// Payment Info
	s.addPaymentInfo(pdf, order)

	pdf.Ln(5)

	// Footer
	s.addFooter(pdf)

	// Check for any errors during PDF generation
	if pdf.Error() != nil {
		return nil, fmt.Errorf("PDF generation error: %v", pdf.Error())
	}

	// Generate PDF to buffer
	var pdfBuffer bytes.Buffer
	if err := pdf.Output(&pdfBuffer); err != nil {
		return nil, fmt.Errorf("PDF output error: %v", err)
	}

	return pdfBuffer.Bytes(), nil
}

func (s *InvoiceService) addHeader(pdf *gofpdf.Fpdf, order models.Order) {
	pdf.SetFont("DejaVu", "B", 16)
	pdf.CellFormat(0, 10, s.safeString(config.C.CompanyName), "", 1, "C", false, 0, "")

	pdf.SetFont("DejaVu", "", 9)
	pdf.CellFormat(0, 5, s.safeString(config.C.CompanyAddress), "", 1, "C", false, 0, "")
	pdf.CellFormat(0, 5, fmt.Sprintf("Điện thoại: %s | Email: %s",
		s.safeString(config.C.CompanyPhone),
		s.safeString(config.C.CompanyEmail)), "", 1, "C", false, 0, "")
}

func (s *InvoiceService) addInvoiceTitle(pdf *gofpdf.Fpdf, order models.Order) {
	pdf.SetFont("DejaVu", "B", 14)
	pdf.CellFormat(0, 10, "HÓA ĐƠN", "", 1, "C", false, 0, "")

	pdf.SetFont("DejaVu", "", 10)
	pdf.CellFormat(0, 5, fmt.Sprintf("Số: %s | Ngày: %s",
		s.safeString(order.OrderNumber),
		time.Now().Format("02/01/2006")), "", 1, "C", false, 0, "")
}

func (s *InvoiceService) addCustomerInfo(pdf *gofpdf.Fpdf, order models.Order) {
	pdf.SetFont("DejaVu", "B", 10)
	pdf.CellFormat(95, 5, "Thông tin khách hàng", "", 0, "L", false, 0, "")
	pdf.CellFormat(95, 5, "Địa chỉ giao hàng", "", 1, "L", false, 0, "")

	pdf.SetFont("DejaVu", "", 9)

	// Customer name
	customerName := ""
	if order.User.ID != 0 {
		customerName = fmt.Sprintf("%s %s",
			s.safeString(order.User.FirstName),
			s.safeString(order.User.LastName))
	}
	shippingName := fmt.Sprintf("%s %s",
		s.safeString(order.ShippingFirstName),
		s.safeString(order.ShippingLastName))

	pdf.CellFormat(95, 4, customerName, "", 0, "L", false, 0, "")
	pdf.CellFormat(95, 4, shippingName, "", 1, "L", false, 0, "")

	// Email & Phone
	customerEmail := ""
	if order.User.ID != 0 {
		customerEmail = s.safeString(order.User.Email)
	}
	pdf.CellFormat(95, 4, customerEmail, "", 0, "L", false, 0, "")
	pdf.CellFormat(95, 4, fmt.Sprintf("Điện thoại: %s", s.safeString(order.ShippingPhone)), "", 1, "L", false, 0, "")

	// Phone & Address
	customerPhone := ""
	if order.User.ID != 0 {
		customerPhone = fmt.Sprintf("Điện thoại: %s", s.safeString(order.User.Phone))
	}
	pdf.CellFormat(95, 4, customerPhone, "", 0, "L", false, 0, "")
	pdf.CellFormat(95, 4, s.safeString(order.ShippingAddress), "", 1, "L", false, 0, "")

	// Ward & District
	pdf.CellFormat(95, 4, "", "", 0, "L", false, 0, "")
	pdf.CellFormat(95, 4, fmt.Sprintf("%s, %s",
		s.safeString(order.ShippingWard),
		s.safeString(order.ShippingDistrict)), "", 1, "L", false, 0, "")

	// City & Postal Code
	pdf.CellFormat(95, 4, "", "", 0, "L", false, 0, "")
	pdf.CellFormat(95, 4, fmt.Sprintf("%s, %s",
		s.safeString(order.ShippingCity),
		s.safeString(order.ShippingPostalCode)), "", 1, "L", false, 0, "")
}

func (s *InvoiceService) addItemsTable(pdf *gofpdf.Fpdf, order models.Order) {
	// Table header
	pdf.SetFont("DejaVu", "B", 9)
	pdf.SetFillColor(240, 240, 240)
	pdf.CellFormat(10, 6, "STT", "1", 0, "C", true, 0, "")
	pdf.CellFormat(80, 6, "Sản phẩm", "1", 0, "L", true, 0, "")
	pdf.CellFormat(25, 6, "Số lượng", "1", 0, "C", true, 0, "")
	pdf.CellFormat(35, 6, "Đơn giá", "1", 0, "R", true, 0, "")
	pdf.CellFormat(40, 6, "Thành tiền", "1", 1, "R", true, 0, "")

	// Table rows
	pdf.SetFont("DejaVu", "", 9)
	for i, item := range order.OrderItems {
		pdf.CellFormat(10, 5, fmt.Sprintf("%d", i+1), "1", 0, "C", false, 0, "")

		// Truncate long product names
		productName := s.safeString(item.Product.Name)
		if len(productName) > 60 {
			productName = productName[:60] + "..."
		}
		pdf.CellFormat(80, 5, productName, "1", 0, "L", false, 0, "")

		pdf.CellFormat(25, 5, fmt.Sprintf("%d", item.Quantity), "1", 0, "C", false, 0, "")
		pdf.CellFormat(35, 5, s.formatCurrency(item.Price), "1", 0, "R", false, 0, "")
		pdf.CellFormat(40, 5, s.formatCurrency(item.Price*float64(item.Quantity)), "1", 1, "R", false, 0, "")
	}
}

func (s *InvoiceService) addSummary(pdf *gofpdf.Fpdf, order models.Order) {
	pdf.SetFont("DejaVu", "", 9)

	pdf.CellFormat(150, 5, "Tạm tính:", "", 0, "R", false, 0, "")
	pdf.CellFormat(40, 5, s.formatCurrency(order.Subtotal), "", 1, "R", false, 0, "")

	pdf.CellFormat(150, 5, fmt.Sprintf("Thuế VAT (%.0f%%):", config.C.TaxRate), "", 0, "R", false, 0, "")
	pdf.CellFormat(40, 5, s.formatCurrency(order.TaxAmount), "", 1, "R", false, 0, "")

	pdf.CellFormat(150, 5, "Phí vận chuyển:", "", 0, "R", false, 0, "")
	pdf.CellFormat(40, 5, s.formatCurrency(order.ShippingFee), "", 1, "R", false, 0, "")

	if order.DiscountAmount > 0 {
		pdf.CellFormat(150, 5, "Giảm giá:", "", 0, "R", false, 0, "")
		pdf.CellFormat(40, 5, s.formatCurrency(-order.DiscountAmount), "", 1, "R", false, 0, "")
	}

	pdf.SetFont("DejaVu", "B", 10)
	pdf.CellFormat(150, 6, "TỔNG CỘNG:", "", 0, "R", false, 0, "")
	pdf.CellFormat(40, 6, s.formatCurrency(order.TotalAmount), "", 1, "R", false, 0, "")
}

func (s *InvoiceService) addPaymentInfo(pdf *gofpdf.Fpdf, order models.Order) {
	pdf.SetFont("DejaVu", "B", 9)
	pdf.CellFormat(0, 5, "Thông tin thanh toán", "", 1, "L", false, 0, "")

	pdf.SetFont("DejaVu", "", 9)
	paymentMethod := s.getPaymentMethodLabel(order.PaymentMethod)
	paymentStatus := s.getPaymentStatusLabel(order.PaymentStatus)

	pdf.CellFormat(0, 5, fmt.Sprintf("Phương thức: %s", paymentMethod), "", 1, "L", false, 0, "")
	pdf.CellFormat(0, 5, fmt.Sprintf("Trạng thái: %s", paymentStatus), "", 1, "L", false, 0, "")
}

func (s *InvoiceService) addFooter(pdf *gofpdf.Fpdf) {
	pdf.SetFont("DejaVu", "", 8)
	pdf.CellFormat(0, 5, fmt.Sprintf("Cảm ơn bạn đã mua sắm tại %s", s.safeString(config.C.CompanyName)), "", 1, "C", false, 0, "")
	pdf.CellFormat(0, 5, "Hóa đơn này được tạo tự động và có giá trị pháp lý", "", 1, "C", false, 0, "")
}

// Helper functions
func (s *InvoiceService) safeString(str string) string {
	if str == "" {
		return "-"
	}
	// Đảm bảo string là UTF-8 hợp lệ
	if !utf8.ValidString(str) {
		// Convert về UTF-8 nếu không hợp lệ
		return string([]rune(str))
	}
	return str
}

func (s *InvoiceService) formatCurrency(amount float64) string {
	if amount < 0 {
		return fmt.Sprintf("-%.0fd", -amount)
	}
	return fmt.Sprintf("%.0fd", amount)
}

func (s *InvoiceService) getPaymentMethodLabel(method string) string {
	switch method {
	case "cod":
		return "Thanh toán khi nhận hàng"
	case "vnpay":
		return "VNPay"
	case "momo":
		return "MoMo"
	case "bank":
		return "Chuyển khoản ngân hàng"
	default:
		return method
	}
}

func (s *InvoiceService) getPaymentStatusLabel(status string) string {
	switch status {
	case "paid":
		return "Đã thanh toán"
	case "pending":
		return "Chờ thanh toán"
	case "failed":
		return "Thất bại"
	case "refunded":
		return "Đã hoàn tiền"
	default:
		return status
	}
}
