// SPDX-License-Identifier: GPL-3.0-or-later

// "From the Times Table 2 to the Multiplication Table 4"
// (content 5b759da7-5090-4761-84ef-00c24bb69523).
//
// This page presents the Times table 2 and the 4 multiplication table side by
// side: each row shows n × 2, that result multiplied by 2 and n × 4, making
// the rule 2 × (2 × n) = 4 × n explicit. The tables and their captions live in
// the content JSON, so they are translated together with the rest of the page.
// The only behavior needed here is the shared navigation block.

function htLoadContent() {
    htWriteNavigation();

    return false;
}
