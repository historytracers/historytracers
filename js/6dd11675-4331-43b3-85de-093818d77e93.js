// SPDX-License-Identifier: GPL-3.0-or-later

// "From the 3 Times Table to the 9 Times Table"
// (content 6dd11675-4331-43b3-85de-093818d77e93).
//
// This page uses short sentences and side-by-side tables to show that
// multiplying the 3 times table by 3 gives the 9 times table:
// (3 x n) x 3 = 9 x n. The tables and their captions live in the content JSON,
// so they are translated together with the rest of the page. The only
// behavior needed here is the shared navigation block.

function htLoadContent() {
    htWriteNavigation();

    return false;
}
