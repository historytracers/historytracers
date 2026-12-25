// SPDX-License-Identifier: GPL-3.0-or-later

function htLoadContent() {
    htAddReligionReflection("#htReligiousReflection");
    $("#SumerianKingListDesc").html(keywords[90]);

    htWriteNavigation();

    htSetImageSrc("imgE", "images/HistoryTracers/Enmebaragesi.png");
    htSetImageSrc("imgKL", "images/Ashmolean/KingList.jpg");

    htSrcInit();

    return false;
}
