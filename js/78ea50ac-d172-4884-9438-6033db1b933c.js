// SPDX-License-Identifier: GPL-3.0-or-later

// "From the 2 and 4 Times Tables to the 8 Times Table"
// (content 78ea50ac-d172-4884-9438-6033db1b933c).
//
// This page uses short sentences and side-by-side tables to show two ways to
// build the 8 times table: doubling the 2 times table twice (2 x 2 x 2) and
// taking the 2 times table four times (2 x 4). The tables and their captions
// live in the content JSON, so they are translated together with the rest of
// the page. The only behavior needed here is the shared navigation block.

function htLoadContent() {
    htWriteNavigation();

    return false;
}
