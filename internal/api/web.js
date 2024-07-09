// Constants for elements in the document
const ACCOUNTWINDOW = document.getElementById('accountWindow');
const ACCOUNTPOPUPCONTAINER = document.getElementById('accountPopUp');
const LOGINBUTTON = document.getElementById('logInButton');
const SIGNUPBUTTON = document.getElementById('signUp');
const SIGNINBUTTON = document.getElementById('signIn');
const CLOSEPOPUPACCOUNT = document.getElementById('closePopUpAccount');
const BANNERCONTAINER = document.getElementById('bannerContainer');
const LAYOUTBODY = document.getElementById('layoutBody');

document.addEventListener('click', function (event) {
    const ISDIVVISIBLE = window.getComputedStyle(ACCOUNTWINDOW).display !== "none";

    // If the account window is visible and the click is outside the popup container and login button, close the window
    if (ISDIVVISIBLE && !ACCOUNTPOPUPCONTAINER.contains(event.target) && !LOGINBUTTON.contains(event.target)) {
        BANNERCONTAINER.classList.remove("blur");
        LAYOUTBODY.classList.remove("blur");
        document.body.classList.remove("noScroll");
        ACCOUNTWINDOW.style.display = 'none';
    }
});

// Event listener for login button to show the account window
LOGINBUTTON.addEventListener('click', () => {
    ACCOUNTWINDOW.style.display = "block";
    BANNERCONTAINER.classList.add("blur");
    LAYOUTBODY.classList.add("blur");
    document.body.classList.add("noScroll");
});

// Event listener for sign-up button to activate the right panel (for switching to the sign-up form)
SIGNUPBUTTON.addEventListener('click', () => {
    ACCOUNTPOPUPCONTAINER.classList.add('rightPanelActive');
});

// Event listener for sign-in button to deactivate the right panel (for switching to the sign-in form)
SIGNINBUTTON.addEventListener('click', (e) => {
    ACCOUNTPOPUPCONTAINER.classList.remove('rightPanelActive');
    fetchNotification(e)
});

// Event listener for close button to hide the account window
CLOSEPOPUPACCOUNT.addEventListener('click', () => {
    BANNERCONTAINER.classList.remove("blur");
    LAYOUTBODY.classList.remove("blur");
    document.body.classList.remove("noScroll");
    ACCOUNTWINDOW.style.display = 'none';
});

document.querySelectorAll(".password-toggle").forEach(function(toggle) {
    toggle.addEventListener("click", function() {
        const PASSWORDINPUT = toggle.previousElementSibling;
        if (PASSWORDINPUT.type === "password") {
            PASSWORDINPUT.type = "text";
            toggle.textContent = "Hide";
        } else {
            PASSWORDINPUT.type = "password";
            toggle.textContent = "Show";
        }
    });
});

document.getElementById('signin-form').addEventListener('submit', (e) => {fetchNotification(e, '/signin')});
document.getElementById('signup-form').addEventListener('submit', (e) => {fetchNotification(e, '/signup')});

function fetchNotification(event, path) {
    event.preventDefault();

    fetch(path, {
        method: 'POST',
        body: new FormData(event.target)
    })
        .then(response => response.json())
        .then(data => {
            showNotification(data.color, data.title, data.displayTime, data.message);
        })
        .catch(error => {
            console.error('Error:', error);
        });

}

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
