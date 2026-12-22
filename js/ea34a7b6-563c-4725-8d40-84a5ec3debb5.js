// SPDX-License-Identifier: GPL-3.0-or-later

var slideIndexea34a7b6 = 0;

/**
 * Moves the image gallery forward or backward.
 * @param {number} n - 1 for the next slide, -1 for the previous one.
 */
function htPlusDivs(n) {
    var x = document.getElementsByClassName("htSlide");

    slideIndexea34a7b6 += n;
    if (slideIndexea34a7b6 == x.length) { slideIndexea34a7b6 = 0; }
    else if (slideIndexea34a7b6 < 0) { slideIndexea34a7b6 = x.length - 1; }
    htShowSlideDivs(x, slideIndexea34a7b6);
}

/**
 * Initializes the gallery page when the content is loaded.
 * @returns {boolean} Always false to stop the default content handler.
 */
function htLoadContent() {
    htWriteNavigation();
    htSetImageSrc("imgBRES140", "images/Archive/BRes140146_0206.jpg");
    htSetImageSrc("imgLL", "images/Archive/LucreciaLeme.png");
    htSetImageSrc("imgPD", "images/Archive/PedroDias.png");
    htSetImageSrc("Experiment", "images/Archive/The_Optics_of_Ibn_al-Haytham_22.jpg");
    htSetImageSrc("imgPoma", "images/Archive/PrimerNuevaCoronicayBuenoGobiernoManuscrito_0362.jpg");
    htSetImageSrc("imgPomaCalendar", "images/Archive/PrimerNuevaCoronicayBuenoGobiernoManuscrito_1140.jpg");
    htSetImageSrc("imgMundus", "images/Archive/mundusnovuslette00vesp_0011.jpg");
    htSetImageSrc("imgDalton73", "images/Archive/newsystemofchemi01daltuoft_0087.jpg");
    htSetImageSrc("imgKhaldunBook1", "images/Archive/16173_0242.jpg");
    htSetImageSrc("imgGraves", "images/Archive/worldssixteencru00grav_0_0011.jpg");
    htPlusDivs(0);

    return false;
}
