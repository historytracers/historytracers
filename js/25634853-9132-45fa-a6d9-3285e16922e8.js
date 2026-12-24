// SPDX-License-Identifier: GPL-3.0-or-later

function htLoadContent() {
    htAddTreeReflection("#myFirstReflection", 55);
    $("#SumerianKingListDesc").html(keywords[90]);

    htWriteNavigation();

    htSetImageSrc("imgCD", "images/BritishMuseum/mid_01020674_001.jpg");
    htSetImageSrc("imgKL", "images/Ashmolean/KingList.jpg");
    htSetImageSrc("imgLVR", "images/Louvre/0001315485_OG.JPG");
    htSetImageSrc("imgPBM", "images/BritishMuseum/mid_WCT24211.jpg");

    htSrcInit();

    return false;
}
