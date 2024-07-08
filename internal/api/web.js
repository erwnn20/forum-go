
const ACCOUNTWINDOW = document.getElementById('accountWindow');
const ACCOUNTPOPUPCONTAINER = document.getElementById('accountPopUp');
const LOGINBUTTON = document.getElementById('logInButton');
const SIGNUPBUTTON = document.getElementById('signUp');
const SIGNINBUTTON = document.getElementById('signIn');
const CLOSEPOPUPACCOUNT = document.getElementById('closePopUpAccount');
const BANNERCONTAINER = document.getElementById('bannerContainer');
const LAYOUTBODY = document.getElementById('layoutBody');


document.addEventListener('click', function(event) {
    const ISDIVVISIBLE = window.getComputedStyle(ACCOUNTWINDOW).display !== "none";

    if (ISDIVVISIBLE && !ACCOUNTPOPUPCONTAINER.contains(event.target) && !LOGINBUTTON.contains(event.target)) {
        BANNERCONTAINER.classList.remove("blur");
        LAYOUTBODY.classList.remove("blur");
        document.body.classList.remove("noScroll");
        ACCOUNTWINDOW.style.display = 'none';
    }
});   

LOGINBUTTON.addEventListener('click', () => {
    ACCOUNTWINDOW.style.display = "block";
    BANNERCONTAINER.classList.add("blur");
    LAYOUTBODY.classList.add("blur");
    document.body.classList.add("noScroll");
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

function updateLogInButton(userLoggedIn, username){
    if (userLoggedIn){
        console.log('Logged in');
        document.getElementById("userName").innerText = "username";
        document.getElementById("logInButton").innerText ="Log out";
        document.getElementById("user").style.display = "inline";
    } else {
        console.log('Logged out');
        document.getElementById("user").style.display = "none";
        document.getElementById("logInButton").innerText ="Log in";
    }
}