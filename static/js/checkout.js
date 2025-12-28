// Checkout Form Handler
document.addEventListener('DOMContentLoaded', function () {
    const submitBtn = document.getElementById('submit-order-btn');

    if (submitBtn) {
        submitBtn.addEventListener('click', handleSubmitOrder);
    }

    // Listen to shipping method changes
    const shippingMethodRadios = document.querySelectorAll('input[name="shipping_method"]');
    shippingMethodRadios.forEach(radio => {
        radio.addEventListener('change', updateShippingFee);
    });

    // Listen to address selection changes
    const addressRadios = document.querySelectorAll('input[name="shipping_address_id"]');
    addressRadios.forEach(radio => {
        radio.addEventListener('change', fillAddressFromSelection);
    });
});

function fillAddressFromSelection(e) {
    const selectedAddressId = e.target.value;
    // Could fetch and fill address details if needed
    console.log('Selected address ID:', selectedAddressId);
}

function updateShippingFee() {
    const selectedMethod = document.querySelector('input[name="shipping_method"]:checked');
    if (!selectedMethod) return;

    const methodLabel = selectedMethod.closest('label');
    const feeText = methodLabel.querySelector('.font-semibold').textContent;
    const fee = parseFloat(feeText.replace(/[^0-9]/g, '')) || 0;

    // Update summary
    const summaryShipping = document.querySelector('.space-y-2 .flex:nth-child(4) span:last-child');
    if (summaryShipping) {
        summaryShipping.textContent = fee.toFixed(0) + 'đ';
        recalculateTotal();
    }
}

function recalculateTotal() {
    const summaryDiv = document.querySelector('.space-y-2');
    if (!summaryDiv) return;

    const subtotalText = summaryDiv.querySelector('.flex:nth-child(1) span:last-child').textContent;
    const discountText = summaryDiv.querySelector('.flex:nth-child(2) span:last-child').textContent;
    const taxText = summaryDiv.querySelector('.flex:nth-child(3) span:last-child').textContent;
    const shippingText = summaryDiv.querySelector('.flex:nth-child(4) span:last-child').textContent;

    const subtotal = parseFloat(subtotalText.replace(/[^0-9]/g, '')) || 0;
    const discount = parseFloat(discountText.replace(/[^0-9]/g, '')) || 0;
    const tax = parseFloat(taxText.replace(/[^0-9]/g, '')) || 0;
    const shipping = parseFloat(shippingText.replace(/[^0-9]/g, '')) || 0;

    const total = subtotal - discount + tax + shipping;

    const totalElement = document.querySelector('.summary-total');
    if (totalElement) {
        totalElement.textContent = total.toFixed(0) + 'đ';
        totalElement.setAttribute('data-value', total);
    }
}

async function handleSubmitOrder(e) {
    e.preventDefault();
    console.log('Submit order button clicked');

    // Disable button to prevent double submission
    const btn = e.target;
    btn.disabled = true;
    btn.textContent = 'Đang xử lý...';

    try {
        // Collect form data
        const orderData = collectOrderData();
        console.log('Order data:', orderData);

        // Validate
        if (!validateOrderData(orderData)) {
            btn.disabled = false;
            btn.textContent = 'Đặt hàng';
            return;
        }

        // Submit order
        const response = await fetch('/checkout/process', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify(orderData)
        });

        const result = await response.json();
        console.log('Response:', result);

        if (response.ok && result.success) {
            // Redirect to success page
            window.location.href = `/checkout/success?order_id=${result.order_id}`;
        } else {
            alert(result.error || 'Có lỗi xảy ra khi đặt hàng. Vui lòng thử lại.');
            btn.disabled = false;
            btn.textContent = 'Đặt hàng';
        }
    } catch (error) {
        console.error('Error submitting order:', error);
        alert('Có lỗi xảy ra. Vui lòng thử lại.');
        btn.disabled = false;
        btn.textContent = 'Đặt hàng';
    }
}

function collectOrderData() {
    // Check if user selected existing address
    const selectedAddressId = document.querySelector('input[name="shipping_address_id"]:checked');

    const data = {
        shipping_address_id: selectedAddressId ? parseInt(selectedAddressId.value) : null,
        shipping_first_name: document.querySelector('input[name="shipping_first_name"]')?.value || '',
        shipping_last_name: document.querySelector('input[name="shipping_last_name"]')?.value || '',
        shipping_phone: document.querySelector('input[name="shipping_phone"]')?.value || '',
        shipping_email: document.querySelector('input[name="shipping_email"]')?.value || '',
        shipping_address: document.querySelector('input[name="shipping_address"]')?.value || '',
        shipping_city: document.querySelector('input[name="shipping_city"]')?.value || '',
        shipping_district: document.querySelector('input[name="shipping_district"]')?.value || '',
        shipping_ward: document.querySelector('input[name="shipping_ward"]')?.value || '',
        shipping_postal_code: document.querySelector('input[name="shipping_postal_code"]')?.value || '',
        shipping_method: document.querySelector('input[name="shipping_method"]:checked')?.value || '',
        payment_method: document.querySelector('input[name="payment_method"]:checked')?.value || '',
        customer_notes: document.querySelector('textarea[name="customer_notes"]')?.value || '',
        voucher_code: document.querySelector('input[name="voucher_code"]')?.value || '',
    };

    return data;
}

function validateOrderData(data) {
    // If no existing address selected, validate new address fields
    if (!data.shipping_address_id) {
        if (!data.shipping_first_name || !data.shipping_last_name) {
            alert('Vui lòng nhập họ và tên người nhận');
            return false;
        }

        if (!data.shipping_phone) {
            alert('Vui lòng nhập số điện thoại người nhận');
            return false;
        }

        if (!data.shipping_address) {
            alert('Vui lòng nhập địa chỉ giao hàng');
            return false;
        }

        if (!data.shipping_city || !data.shipping_district || !data.shipping_ward) {
            alert('Vui lòng nhập đầy đủ thông tin Tỉnh/Thành, Quận/Huyện, Phường/Xã');
            return false;
        }
    }

    if (!data.shipping_method) {
        alert('Vui lòng chọn phương thức giao hàng');
        return false;
    }

    if (!data.payment_method) {
        alert('Vui lòng chọn phương thức thanh toán');
        return false;
    }

    return true;
}