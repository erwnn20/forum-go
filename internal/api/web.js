const ACCOUNTWINDOW = document.getElementById('accountWindow');
const ACCOUNTPOPUPCONTAINER = document.getElementById('accountPopUp');
const LOGINBUTTON = document.getElementById('logInButton');
const SIGNUPBUTTON = document.getElementById('signUp');
const SIGNINBUTTON = document.getElementById('signIn');
const CLOSEPOPUPACCOUNT = document.getElementById('closePopUpAccount');


document.addEventListener('click', function(event) {
    const ISDIVVISIBLE = window.getComputedStyle(ACCOUNTWINDOW).display !== "none";

    if (ISDIVVISIBLE && !ACCOUNTPOPUPCONTAINER.contains(event.target) && !LOGINBUTTON.contains(event.target)) {
        ACCOUNTWINDOW.style.display = 'none';
    }
});   

LOGINBUTTON.addEventListener('click', () => {
    ACCOUNTWINDOW.style.display = "block";
});

SIGNUPBUTTON.addEventListener('click', () => {
    ACCOUNTPOPUPCONTAINER.classList.add('rightPanelActive');
});

SIGNINBUTTON.addEventListener('click', () => {
    ACCOUNTPOPUPCONTAINER.classList.remove('rightPanelActive');
});

CLOSEPOPUPACCOUNT.addEventListener('click', () => {
    ACCOUNTWINDOW.style.display = "none";
});
