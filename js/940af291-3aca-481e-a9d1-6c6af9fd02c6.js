// SPDX-License-Identifier: GPL-3.0-or-later

// "From the 2 and 3 Times Tables to the 6 Times Table"
// (content 940af291-3aca-481e-a9d1-6c6af9fd02c6).
//
// This page uses short sentences and side-by-side tables to show that doubling
// the 3 times table, or taking the 2 times table three times, builds the 6
// times table: (3 × n) × 2 = 6 × n and (2 × n) × 3 = 6 × n. The tables and
// their captions live in the content JSON, so they are translated together
// with the rest of the page. The only behavior needed here is the shared
// navigation block.

function htLoadContent() {
    htWriteNavigation();

    return false;
}
