function showNotification(color, title, displayTime, message) {
    if (!document.getElementById('notification-container')) {
        const container = document.createElement('div');
        container.id = 'notification-container';
        container.style.position = 'fixed';
        container.style.top = '10px';
        container.style.right = '10px';
        container.style.zIndex = '9999';
        document.body.appendChild(container);
    }

    const notification = document.createElement('div');
    notification.className = 'notification';
    notification.style.backgroundColor = color;
    notification.style.color = '#fff';
    notification.style.padding = '10px';
    notification.style.marginBottom = '10px';
    notification.style.borderRadius = '5px';
    notification.style.boxShadow = '0 2px 10px rgba(0, 0, 0, 0.1)';
    notification.style.opacity = '0';
    notification.style.transition = 'opacity 0.5s, transform 0.5s';
    notification.style.transform = 'translateX(100%)';

    const notificationTitle = document.createElement('strong');
    notificationTitle.innerText = title;
    notificationTitle.style.display = 'block';
    notification.appendChild(notificationTitle);

    const notificationMessage = document.createElement('span');
    notificationMessage.innerText = message;
    notification.appendChild(notificationMessage);

    document.getElementById('notification-container').appendChild(notification);

    setTimeout(() => {
        notification.style.opacity = '1';
        notification.style.transform = 'translateX(0)';
    }, 10);

    setTimeout(() => {
        notification.style.opacity = '0';
        notification.style.transform = 'translateX(100%)';
        setTimeout(() => {
            notification.remove();
        }, 500);
    }, displayTime);
}
