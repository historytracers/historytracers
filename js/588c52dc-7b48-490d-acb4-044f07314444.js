// SPDX-License-Identifier: GPL-3.0-or-later

function htLoadContent() {
    htAddTreeReflection("#myFirstReflection", 55);
    htAddTreeReflection("#GenealogicalLimit", 72);
    htAddTreeReflection("#GenealogicalZero", 73);

    htWriteNavigation();

    htSrcInit();

    return false;
}
