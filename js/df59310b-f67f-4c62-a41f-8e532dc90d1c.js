// SPDX-License-Identifier: GPL-3.0-or-later

var slideIndexdf59310b = 0;

function htPlusDivs(n) {
    var x = document.getElementsByClassName("htSlide");
    if (!x) {
        return;
    }

    slideIndexdf59310b += n;
    if (slideIndexdf59310b == x.length) {
        slideIndexdf59310b = 0;
    } else if (slideIndexdf59310b < 0) {
        slideIndexdf59310b = x.length - 1;
    }

    htShowSlideDivs(x, slideIndexdf59310b);
}

function htLoadContent() {
    htSetImageSrc("CEast", "images/Copan/CopanStelaC.jpg");
    htSetImageSrc("CWest", "images/Copan/CopanStelaCBeard.jpg");
    htSetImageSrc("imgCopanStelaA", "images/Copan/StelaACopan.jpg");
    htSetImageSrc("imgCopanTemple", "images/Copan/Temple16Copan.png");
    htSetImageSrc("imgCopanTemple2", "images/Copan/RosalilaReconstruction.jpg");
    htSetImageSrc("imgCopanWholeTextSA", "images/Copan/CopanWholeTextStelaAltar.png");

    try {
        htAddAlterQImages(".htSlides");
        htPlusDivs(0);
    } catch (e) {
        console.error("Slides failed", e);
    }
    htAddTreeReflection("#myFirstReflection", 55);

    htWriteNavigation();

    htSrcInit();

    return false;
}
