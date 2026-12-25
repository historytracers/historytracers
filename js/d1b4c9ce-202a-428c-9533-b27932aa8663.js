// SPDX-License-Identifier: GPL-3.0-or-later

function htLoadContent() {
    htAddReligionReflection("#htReligiousReflection");
    $("#SumerianKingListDesc").html(keywords[90]);

    htWriteNavigation();

    htSetImageSrc("imgEA", "images/Ashmolean/10015.jpg");
    htSetImageSrc("imgGilgamesh", "images/BritishMuseum/mid_00107404_001.jpg");
    htSetImageSrc("imgKL", "images/Ashmolean/KingList.jpg");
    htSetImageSrc("imgLugalbanda", "images/BritishMuseum/mid_00846714_001.jpg");

    htSrcInit();

    return false;
}
