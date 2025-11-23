document.addEventListener('DOMContentLoaded', () => {
    // Гамбургер-меню
    const hamburger = document.querySelector('.hamburger');
    const navMobile = document.querySelector('.nav-mobile');
    
    if (hamburger && navMobile) {
        hamburger.addEventListener('click', () => {
            hamburger.classList.toggle('active');
            navMobile.classList.toggle('active');
        });
    }

    // Закрытие меню при клике на ссылку
    const navLinks = navMobile?.querySelectorAll('a');
    navLinks?.forEach(link => {
        link.addEventListener('click', () => {
            hamburger.classList.remove('active');
            navMobile.classList.remove('active');
        });
    });

    // Скрытие сообщений
    const errorMessage = document.querySelector('.error');
    const successMessage = document.querySelector('.success');

    if (errorMessage) {
        setTimeout(() => {
            errorMessage.classList.add('hidden');
        }, 3000);
    }

    if (successMessage) {
        setTimeout(() => {
            successMessage.classList.add('hidden');
        }, 3000);
    }

    // Загрузочная анимация для постов и комментариев
    const lists = document.querySelectorAll('.post-list, .comment-list');
    lists.forEach(list => {
        list.classList.add('loading');
        setTimeout(() => {
            list.classList.remove('loading');
        }, 1000);
    });
});