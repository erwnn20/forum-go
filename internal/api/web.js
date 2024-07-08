// Constants for elements in the document
const ACCOUNTWINDOW = document.getElementById('accountWindow');
const ACCOUNTPOPUPCONTAINER = document.getElementById('accountPopUp');
const LOGINBUTTON = document.getElementById('logInButton');
const SIGNUPBUTTON = document.getElementById('signUp');
const SIGNINBUTTON = document.getElementById('signIn');
const CLOSEPOPUPACCOUNT = document.getElementById('closePopUpAccount');
const BANNERCONTAINER = document.getElementById('bannerContainer');
const LAYOUTBODY = document.getElementById('layoutBody');

// Event listener for document click to close the account window if clicked outside
document.addEventListener('click', function(event) {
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
SIGNINBUTTON.addEventListener('click', () => {
    ACCOUNTPOPUPCONTAINER.classList.remove('rightPanelActive');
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
