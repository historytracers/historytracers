// SPDX-License-Identifier: GPL-3.0-or-later

function htLoadContent() {
    htAddTreeReflection("#myFirstReflection", 55);
    $("#bndPortugal").html(keywords[88]);
    $("#ANTTPortugal1").html(keywords[89]);
    $("#ANTTPortugal2").html(keywords[89]);
    $("#ANTTPortugal3").html(keywords[89]);

    htWriteNavigation();

    htSetImageSrc("ArmsAntonio", "images/ANTT/ANTTPT-TT-CR-D-A-1-19_m0236.jpg");
    htSetImageSrc("ArmsMaertin", "images/ANTT/ANTTPT-TT-CR-D-A-1-19_m0235.jpg");
    htSetImageSrc("bndPortugal6r", "images/BibliotecaNacionalDigital/BNDTordesillas_6r.jpg");
    htSetImageSrc("PDPFamilyTree", "images/ANTT/ANTT_PT-TT-TSO-CG-A-008-001-23165_m0062_derivada.jpg");

    htSrcInit();

    return false;
}
