// Checkout form handling
console.log('Checkout.js loaded');

document.addEventListener('DOMContentLoaded', function () {
    console.log('DOM loaded');
    const submitBtn = document.getElementById('submit-order-btn');
    console.log('Submit button:', submitBtn);

    if (submitBtn) {
        console.log('Adding click listener to submit button');
        submitBtn.addEventListener('click', function (e) {
            e.preventDefault();
            console.log('Submit button clicked!');
            handleCheckout();
        });
    } else {
        console.error('Submit button not found!');
    }
});

async function handleCheckout() {
    const submitBtn = document.getElementById('submit-order-btn');
    const originalText = submitBtn.innerHTML;

    // Validate form
    const errors = validateCheckoutForm();
    if (errors.length > 0) {
        showErrors(errors);
        return;
    }

    // Disable button and show loading
    submitBtn.disabled = true;
    submitBtn.innerHTML = '<i class="fas fa-spinner fa-spin mr-2"></i>Đang xử lý...';

    try {
        // Get form data
        const formData = getCheckoutFormData();

        // Submit order
        const response = await fetch('/orders', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify(formData)
        });

        const data = await response.json();

        if (response.ok) {
            // Success - redirect to success page
            window.location.href = `/checkout/success?order_id=${data.order_id}`;
        } else {
            // Error
            showError(data.error || 'Có lỗi xảy ra khi tạo đơn hàng');
            submitBtn.disabled = false;
            submitBtn.innerHTML = originalText;
        }
    } catch (error) {
        console.error('Checkout error:', error);
        showError('Có lỗi xảy ra. Vui lòng thử lại sau.');
        submitBtn.disabled = false;
        submitBtn.innerHTML = originalText;
    }
}

function validateCheckoutForm() {
    const errors = [];

    // Check shipping address
    const hasSelectedAddress = document.querySelector('input[name="shipping_address_id"]:checked');
    const hasNewAddress = document.querySelector('input[name="shipping_first_name"]').value.trim();

    if (!hasSelectedAddress && !hasNewAddress) {
        errors.push('Vui lòng chọn hoặc nhập địa chỉ giao hàng');
    }

    // Check payment method
    const paymentMethod = document.querySelector('input[name="payment_method"]:checked');
    if (!paymentMethod) {
        errors.push('Vui lòng chọn phương thức thanh toán');
    }

    // Validate new address if provided
    if (hasNewAddress) {
        const firstName = document.querySelector('input[name="shipping_first_name"]').value.trim();
        const lastName = document.querySelector('input[name="shipping_last_name"]').value.trim();
        const phone = document.querySelector('input[name="shipping_phone"]').value.trim();
        const address = document.querySelector('input[name="shipping_address"]').value.trim();
        const city = document.querySelector('input[name="shipping_city"]').value.trim();

        if (!firstName || !lastName) {
            errors.push('Vui lòng nhập đầy đủ họ tên');
        }
        if (!phone) {
            errors.push('Vui lòng nhập số điện thoại');
        } else if (!/^[0-9]{10,11}$/.test(phone.replace(/\s/g, ''))) {
            errors.push('Số điện thoại không hợp lệ');
        }
        if (!address) {
            errors.push('Vui lòng nhập địa chỉ');
        }
        if (!city) {
            errors.push('Vui lòng nhập tỉnh/thành phố');
        }
    }

    return errors;
}

function getCheckoutFormData() {
    const formData = {
        payment_method: document.querySelector('input[name="payment_method"]:checked')?.value,
        customer_notes: document.querySelector('textarea[name="customer_notes"]')?.value || '',
        voucher_code: document.querySelector('input[name="voucher_code"]')?.value || '',
    };

    // Get shipping address
    const selectedAddress = document.querySelector('input[name="shipping_address_id"]:checked');
    if (selectedAddress) {
        formData.shipping_address_id = parseInt(selectedAddress.value);
    } else {
        // Use new address
        formData.shipping_first_name = document.querySelector('input[name="shipping_first_name"]').value.trim();
        formData.shipping_last_name = document.querySelector('input[name="shipping_last_name"]').value.trim();
        formData.shipping_phone = document.querySelector('input[name="shipping_phone"]').value.trim();
        formData.shipping_address = document.querySelector('input[name="shipping_address"]').value.trim();
        formData.shipping_city = document.querySelector('input[name="shipping_city"]').value.trim();
        formData.shipping_district = document.querySelector('input[name="shipping_district"]').value.trim();
        formData.shipping_ward = document.querySelector('input[name="shipping_ward"]').value.trim();
        formData.shipping_postal_code = document.querySelector('input[name="shipping_postal_code"]')?.value.trim() || '';
    }

    // Get shipping method
    const shippingMethod = document.querySelector('input[name="shipping_method"]:checked');
    if (shippingMethod) {
        formData.shipping_method = shippingMethod.value;
    }

    return formData;
}

function showErrors(errors) {
    const errorHtml = `
        <div class="fixed top-4 right-4 bg-red-100 border border-red-400 text-red-700 px-4 py-3 rounded shadow-lg z-50" role="alert">
            <div class="flex items-start">
                <div class="flex-shrink-0">
                    <svg class="w-5 h-5 text-red-500" fill="currentColor" viewBox="0 0 20 20">
                        <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clip-rule="evenodd"></path>
                    </svg>
                </div>
                <div class="ml-3">
                    <h3 class="text-sm font-medium">Vui lòng kiểm tra lại thông tin:</h3>
                    <ul class="mt-2 text-sm list-disc list-inside">
                        ${errors.map(err => `<li>${err}</li>`).join('')}
                    </ul>
                </div>
                <button onclick="this.parentElement.parentElement.remove()" class="ml-auto -mx-1.5 -my-1.5 text-red-500 hover:text-red-700">
                    <svg class="w-5 h-5" fill="currentColor" viewBox="0 0 20 20">
                        <path fill-rule="evenodd" d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z" clip-rule="evenodd"></path>
                    </svg>
                </button>
            </div>
        </div>
    `;

    document.body.insertAdjacentHTML('beforeend', errorHtml);

    // Auto remove after 5 seconds
    setTimeout(() => {
        const alert = document.querySelector('.fixed.top-4.right-4');
        if (alert) alert.remove();
    }, 5000);
}

function showError(message) {
    showErrors([message]);
}

// Apply voucher
function applyVoucher() {
    const voucherCode = document.querySelector('input[name="voucher_code"]').value.trim();

    if (!voucherCode) {
        showError('Vui lòng nhập mã giảm giá');
        return;
    }

    // Show loading
    const applyBtn = event.target;
    const originalText = applyBtn.innerHTML;
    applyBtn.disabled = true;
    applyBtn.innerHTML = '<i class="fas fa-spinner fa-spin"></i>';

    fetch('/vouchers/validate', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json',
        },
        body: JSON.stringify({ code: voucherCode })
    })
        .then(response => response.json())
        .then(data => {
            if (data.valid) {
                showSuccess('Áp dụng mã giảm giá thành công!');
                // Update price summary
                updatePriceSummary(data.discount);
            } else {
                showError(data.error || 'Mã giảm giá không hợp lệ');
            }
        })
        .catch(error => {
            console.error('Voucher error:', error);
            showError('Có lỗi xảy ra khi áp dụng mã giảm giá');
        })
        .finally(() => {
            applyBtn.disabled = false;
            applyBtn.innerHTML = originalText;
        });
}

function showSuccess(message) {
    const successHtml = `
        <div class="fixed top-4 right-4 bg-green-100 border border-green-400 text-green-700 px-4 py-3 rounded shadow-lg z-50" role="alert">
            <div class="flex items-center">
                <svg class="w-5 h-5 text-green-500 mr-2" fill="currentColor" viewBox="0 0 20 20">
                    <path fill-rule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clip-rule="evenodd"></path>
                </svg>
                <span>${message}</span>
                <button onclick="this.parentElement.parentElement.remove()" class="ml-4 text-green-500 hover:text-green-700">
                    <svg class="w-5 h-5" fill="currentColor" viewBox="0 0 20 20">
                        <path fill-rule="evenodd" d="M4.293 4.293a1 1 0 011.414 0L10 8.586l4.293-4.293a1 1 0 111.414 1.414L11.414 10l4.293 4.293a1 1 0 01-1.414 1.414L10 11.414l-4.293 4.293a1 1 0 01-1.414-1.414L8.586 10 4.293 5.707a1 1 0 010-1.414z" clip-rule="evenodd"></path>
                    </svg>
                </button>
            </div>
        </div>
    `;

    document.body.insertAdjacentHTML('beforeend', successHtml);

    setTimeout(() => {
        const alert = document.querySelector('.fixed.top-4.right-4.bg-green-100');
        if (alert) alert.remove();
    }, 3000);
}

function updatePriceSummary(discount) {
    // Update discount amount in summary
    const discountElement = document.querySelector('.summary-discount');
    if (discountElement) {
        discountElement.textContent = `-${discount.toLocaleString('vi-VN')}đ`;
    }

    // Recalculate total
    const subtotal = parseFloat(document.querySelector('.summary-subtotal')?.dataset.value || 0);
    const tax = parseFloat(document.querySelector('.summary-tax')?.dataset.value || 0);
    const shipping = parseFloat(document.querySelector('.summary-shipping')?.dataset.value || 0);
    const total = subtotal + tax + shipping - discount;

    const totalElement = document.querySelector('.summary-total');
    if (totalElement) {
        totalElement.textContent = `${total.toLocaleString('vi-VN')}đ`;
    }
}
