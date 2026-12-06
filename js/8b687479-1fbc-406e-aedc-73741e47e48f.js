// SPDX-License-Identifier: GPL-3.0-or-later

// "From the 6 Times Table to the 7 Times Table"
// (content 8b687479-1fbc-406e-aedc-73741e47e48f).
//
// This page uses short sentences and side-by-side tables to show that adding
// one more group to the 6 times table gives the 7 times table:
// 6 x n + n = 7 x n. The tables and their captions live in the content JSON,
// so they are translated together with the rest of the page. The only
// behavior needed here is the shared navigation block.

function htLoadContent() {
    htWriteNavigation();

    return false;
}
