
function toggleUserMenu() {
    const menu = document.getElementById('user-menu');
    menu.classList.toggle('hidden');
}

// Đóng menu khi click ra ngoài
document.addEventListener('click', function (e) {
    const menu = document.getElementById('user-menu');
    const button = e.target.closest('button[onclick="toggleUserMenu()"]');

    if (!menu.contains(e.target) && !button) {
        menu.classList.add('hidden');
    }
});

