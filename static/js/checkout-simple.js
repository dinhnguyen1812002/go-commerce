// Simple checkout handler - No dependencies
(function () {
    'use strict';

    console.log('Checkout script loaded');

    // Wait for DOM
    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', init);
    } else {
        init();
    }

    function init() {
        console.log('Initializing checkout');

        const submitBtn = document.getElementById('submit-order-btn');
        console.log('Found submit button:', submitBtn);

        if (!submitBtn) {
            console.error('Submit button #submit-order-btn not found!');
            return;
        }

        submitBtn.addEventListener('click', handleSubmit);
        console.log('Click handler attached');
    }

    function handleSubmit(e) {
        e.preventDefault();
        console.log('Button clicked!');

        const btn = e.target;
        const originalText = btn.innerHTML;

        // Validate
        const errors = validate();
        if (errors.length > 0) {
            alert('Lỗi:\n' + errors.join('\n'));
            return;
        }

        // Show loading
        btn.disabled = true;
        btn.innerHTML = '<i class="fas fa-spinner fa-spin mr-2"></i>Đang xử lý...';

        // Get form data
        const data = getFormData();
        console.log('Form data:', data);

        // Submit
        fetch('/orders', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify(data)
        })
            .then(response => {
                console.log('Response status:', response.status);
                return response.json();
            })
            .then(result => {
                console.log('Result:', result);
                if (result.order_id) {
                    window.location.href = '/checkout/success?order_id=' + result.order_id;
                } else if (result.error) {
                    alert('Lỗi: ' + result.error);
                    btn.disabled = false;
                    btn.innerHTML = originalText;
                }
            })
            .catch(error => {
                console.error('Error:', error);
                alert('Có lỗi xảy ra: ' + error.message);
                btn.disabled = false;
                btn.innerHTML = originalText;
            });
    }

    function validate() {
        const errors = [];

        // Check address
        const hasAddress = document.querySelector('input[name="shipping_address_id"]:checked');
        const hasNewAddress = document.querySelector('input[name="shipping_first_name"]')?.value.trim();

        if (!hasAddress && !hasNewAddress) {
            errors.push('Vui lòng chọn hoặc nhập địa chỉ giao hàng');
        }

        // Check shipping method
        const hasShipping = document.querySelector('input[name="shipping_method"]:checked');
        if (!hasShipping) {
            errors.push('Vui lòng chọn phương thức giao hàng');
        }

        // Check payment
        const hasPayment = document.querySelector('input[name="payment_method"]:checked');
        if (!hasPayment) {
            errors.push('Vui lòng chọn phương thức thanh toán');
        }

        return errors;
    }

    function getFormData() {
        const data = {
            payment_method: document.querySelector('input[name="payment_method"]:checked')?.value || '',
            customer_notes: document.querySelector('textarea[name="customer_notes"]')?.value || '',
            voucher_code: document.querySelector('input[name="voucher_code"]')?.value || '',
        };

        // Address
        const selectedAddress = document.querySelector('input[name="shipping_address_id"]:checked');
        if (selectedAddress) {
            data.shipping_address_id = parseInt(selectedAddress.value);
        } else {
            data.shipping_first_name = document.querySelector('input[name="shipping_first_name"]')?.value.trim() || '';
            data.shipping_last_name = document.querySelector('input[name="shipping_last_name"]')?.value.trim() || '';
            data.shipping_phone = document.querySelector('input[name="shipping_phone"]')?.value.trim() || '';
            data.shipping_address = document.querySelector('input[name="shipping_address"]')?.value.trim() || '';
            data.shipping_city = document.querySelector('input[name="shipping_city"]')?.value.trim() || '';
            data.shipping_district = document.querySelector('input[name="shipping_district"]')?.value.trim() || '';
            data.shipping_ward = document.querySelector('input[name="shipping_ward"]')?.value.trim() || '';
            data.shipping_postal_code = document.querySelector('input[name="shipping_postal_code"]')?.value.trim() || '';
        }

        // Shipping method
        const shippingMethod = document.querySelector('input[name="shipping_method"]:checked');
        if (shippingMethod) {
            data.shipping_method = shippingMethod.value;
        }

        return data;
    }
})();
