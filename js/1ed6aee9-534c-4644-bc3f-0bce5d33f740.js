// SPDX-License-Identifier: GPL-3.0-or-later

// Printable multiplication groups — Times table board game
// (content 1ed6aee9-534c-4644-bc3f-0bce5d33f740).
//
// The printed pack is deliberately small: one page with the 0 to 10 times
// table, one page comparing the 2 and 4 times tables, two pages comparing the
// 2, 3 and 6 times tables, one page comparing the 6 and 7 times tables, one
// page comparing the 2, 4 and 8 times tables, one page comparing the 3 and 9
// times tables, and one cut-out sheet for each UTF-8 object used by the online
// multiplication tables. An object
// sheet has ten rectangles for each group
// size from 1 to 10 (ten pairs of dogs, ten groups of three dogs, and so on)
// and ten empty rectangles for the table of zero. The on-screen widget keeps
// the familiar multiplication-table presentation of ht_math.js: hover a
// product and the groups of the selected object are drawn beside it.

var HT_BOARD_MULT_GROUPS_MIN_GROUP = 1;
var HT_BOARD_MULT_GROUPS_MAX_GROUP = 10;
var HT_BOARD_MULT_GROUPS_CARDS_PER_ROW = 10;
var HT_BOARD_MULT_GROUPS_DEFAULT_TABLE = 1;
// Fallback object when htMultiplicationTableObjects is not available (for
// example in a sandboxed unit test). It is the default star of the times
// tables in ht_math.js.
var HT_BOARD_MULT_GROUPS_FALLBACK_OBJECT = "⭐";

function htBoardMultGroupsPrintHTML(html) {
    var iframe = document.createElement("iframe");
    iframe.setAttribute("aria-hidden", "true");
    iframe.style.position = "fixed";
    iframe.style.left = "-10000px";
    iframe.style.top = "0";
    iframe.style.width = "1123px";
    iframe.style.height = "794px";
    iframe.style.border = "0";
    document.body.appendChild(iframe);

    var win = iframe.contentWindow;
    var doc = win.document;
    doc.open();
    doc.write(html);
    doc.close();

    var cleanup = function () {
        if (iframe.parentNode) {
            iframe.remove();
        }
    };

    win.onafterprint = cleanup;

    window.setTimeout(function () {
        try {
            win.focus();
            win.print();
        } catch (error) {
            console.error("Printing the multiplication groups failed:", error);
            cleanup();
        }
    }, 300);

    window.setTimeout(cleanup, 60000);

    return false;
}

// Returns the plain emoji of one object. The cut-out rectangles repeat this
// text, so the sheet stays light in the DOM even with one hundred groups.
function htBoardMultGroupsObject(index) {
    if (typeof htMultiplicationTableObjects !== "undefined" &&
        index >= 0 && index < htMultiplicationTableObjects.length) {
        return htMultiplicationTableObjects[index].option;
    }
    return HT_BOARD_MULT_GROUPS_FALLBACK_OBJECT;
}

// Width available for one row of ten cut-out rectangles, in millimetres: the
// A4 landscape sheet is 277mm wide, minus the 8mm side padding, the 24mm
// label and the 2mm gap between the label and the cards.
var HT_BOARD_MULT_GROUPS_ROW_MM = 243;
var HT_BOARD_MULT_GROUPS_GAP_MM = 1;
var HT_BOARD_MULT_GROUPS_CARD_EXTRA_MM = 1.2;
var HT_BOARD_MULT_GROUPS_SAFETY = 0.92;
// One point is 1/72 inch, so a 100px canvas measurement (96 CSS pixels per
// inch) is converted to millimetres per point.
var HT_BOARD_MULT_GROUPS_MM_PER_PT = 25.4 / 72;
var HT_BOARD_MULT_GROUPS_WIDTH_CACHE = {};

// Measures how wide one emoji is at 100px. Canvas uses the same emoji
// fallback font as the page, so the computed size adapts to the real glyph
// instead of assuming a fixed advance width.
function htBoardMultGroupsIconWidth(icon) {
    if (Object.prototype.hasOwnProperty.call(HT_BOARD_MULT_GROUPS_WIDTH_CACHE, icon)) {
        return HT_BOARD_MULT_GROUPS_WIDTH_CACHE[icon];
    }

    var width = 124.6;
    try {
        var canvas = document.createElement("canvas");
        var ctx = canvas.getContext("2d");
        if (ctx) {
            ctx.font = "100px sans-serif";
            var measured = ctx.measureText(icon).width;
            if (measured > 0) {
                width = measured;
            }
        }
    } catch (error) {
    }

    HT_BOARD_MULT_GROUPS_WIDTH_CACHE[icon] = width;
    return width;
}

// A card only has to hold one group (the largest one has ten objects), so the
// size is computed from the width of ten emojis rather than one hundred.
function htBoardMultGroupsFontSize(icon) {
    var cardWidth = (HT_BOARD_MULT_GROUPS_ROW_MM -
        (HT_BOARD_MULT_GROUPS_CARDS_PER_ROW - 1) * HT_BOARD_MULT_GROUPS_GAP_MM) /
        HT_BOARD_MULT_GROUPS_CARDS_PER_ROW - HT_BOARD_MULT_GROUPS_CARD_EXTRA_MM;
    var iconWidthMmPerPoint = htBoardMultGroupsIconWidth(icon) / 100 * HT_BOARD_MULT_GROUPS_MM_PER_PT;
    var size = (cardWidth * HT_BOARD_MULT_GROUPS_SAFETY) /
        (HT_BOARD_MULT_GROUPS_MAX_GROUP * iconWidthMmPerPoint);

    if (size > 12) {
        size = 12;
    }
    if (size < 3.5) {
        size = 3.5;
    }
    return Math.round(size * 10) / 10;
}

// Builds the ten cut-out rectangles of one row. The zero row keeps the dashed
// borders but leaves the rectangles empty, so "zero groups of nothing" can be
// cut out and counted like the other cards.
function htBoardMultGroupsCardsHTML(groupSize, icon) {
    var content = "";
    if (groupSize > 0) {
        for (var i = 0; i < groupSize; i++) {
            content += icon;
        }
    }

    var cards = "";
    for (var c = 0; c < HT_BOARD_MULT_GROUPS_CARDS_PER_ROW; c++) {
        cards += "<span class=\"htBoardMultGroupsGroup" +
            (groupSize === 0 ? " htBoardMultGroupsEmptyGroup" : "") +
            "\">" + content + "</span>";
    }
    return cards;
}

function htBoardMultGroupsRowHTML(groupSize, icon) {
    var product = groupSize * HT_BOARD_MULT_GROUPS_CARDS_PER_ROW;
    return "<div class=\"htBoardMultGroupsRow\">" +
        "<div class=\"htBoardMultGroupsLabel\">" + groupSize + " × " +
        HT_BOARD_MULT_GROUPS_CARDS_PER_ROW + " = " + product + "</div>" +
        "<div class=\"htBoardMultGroupsGroups\">" +
        htBoardMultGroupsCardsHTML(groupSize, icon) +
        "</div></div>";
}

// One sheet per object: eleven rows (0 to 10), each row with ten cut-out
// rectangles. The sheets are generated from htMultiplicationTableObjects, so
// every emoji used by the times-table lessons is included automatically.
function htBoardMultGroupsSheetHTML(objectIndex) {
    var icon = htBoardMultGroupsObject(objectIndex);
    var rows = "";
    for (var size = 0; size <= HT_BOARD_MULT_GROUPS_MAX_GROUP; size++) {
        rows += htBoardMultGroupsRowHTML(size, icon);
    }

    return "<div class=\"htBoardSheet htBoardMultGroupsSheet\" data-object=\"" +
        objectIndex + "\" style=\"--htmtg-size: " + htBoardMultGroupsFontSize(icon) + "pt;\">" +
        "<div class=\"htBoardSheetTitle\">" + icon +
        " &middot; 0 × 10 … 10 × 10</div>" +
        "<div class=\"htBoardMultGroupsTable\">" + rows + "</div></div>";
}

function htBoardMultGroupsBuild() {
    var target = document.getElementById("htBoardMultGroups");
    if (!target) {
        return;
    }

    var objectCount = (typeof htMultiplicationTableObjects !== "undefined") ?
        htMultiplicationTableObjects.length : 1;
    var html = "";
    for (var o = 0; o < objectCount; o++) {
        html += htBoardMultGroupsSheetHTML(o);
    }
    target.innerHTML = html;
}

// Renders one of the interactive multiplication tables of ht_math.js, exactly
// like the multiplication lessons: hover a product on one side and the matching
// groups of the selected object are drawn on the other side.
function htBoardMultGroupsWriteTable(tableValue) {
    var target = document.getElementById("htBoardMultOnlineTable");
    if (!target) {
        return;
    }
    target.innerHTML = "";
    htWriteMultiplicationTable("#htBoardMultOnlineTable", tableValue);
}

function htBoardMultGroupsInitOnline() {
    var container = document.getElementById("htBoardMultOnline");
    if (!container) {
        return;
    }

    var label = "Table of ";
    if (typeof mathKeywords !== "undefined" && mathKeywords.length > 16 && mathKeywords[16]) {
        label = mathKeywords[16];
    }

    var options = "";
    for (var t = HT_BOARD_MULT_GROUPS_MIN_GROUP; t <= HT_BOARD_MULT_GROUPS_MAX_GROUP; t++) {
        options += "<option value=\"" + t + "\"" +
            (t === HT_BOARD_MULT_GROUPS_DEFAULT_TABLE ? " selected" : "") +
            ">" + t + "</option>";
    }

    container.innerHTML = "<div class=\"htBoardMultOnlineHead\">" +
        "<label for=\"htBoardMultTableSelect\">" + label + "</label>" +
        "<select id=\"htBoardMultTableSelect\" class=\"htBoardMultSelect\">" + options + "</select>" +
        "</div><div id=\"htBoardMultOnlineTable\"></div>";

    var select = document.getElementById("htBoardMultTableSelect");
    if (select) {
        select.addEventListener("change", function () {
            htBoardMultGroupsWriteTable(parseInt(this.value, 10));
        });
    }

    htBoardMultGroupsWriteTable(HT_BOARD_MULT_GROUPS_DEFAULT_TABLE);
}

// Prints only the table page, the six relationship pages and the twenty
// object sheets: twenty-seven pages instead of the old one-sheet-per-table pack.
function htBoardMultGroupsPrintParts() {
    var tableSheet = document.getElementById("htBoardMultTableSheet");
    var relSheet = document.getElementById("htBoardRelSheet");
    var rel236Sheet = document.getElementById("htBoardRel236Sheet");
    var rel236Sheet2 = document.getElementById("htBoardRel236From2Sheet");
    var rel67Sheet = document.getElementById("htBoardRel67Sheet");
    var rel248Sheet = document.getElementById("htBoardRel248Sheet");
    var rel39Sheet = document.getElementById("htBoardRel39Sheet");
    var groupSheets = document.querySelectorAll(".htBoardMultGroupsSheet");
    if (!tableSheet || !relSheet || !rel236Sheet || !rel236Sheet2 || !rel67Sheet || !rel248Sheet || !rel39Sheet || groupSheets.length === 0) {
        return false;
    }

    var clones = [tableSheet.cloneNode(true), relSheet.cloneNode(true), rel236Sheet.cloneNode(true), rel236Sheet2.cloneNode(true), rel67Sheet.cloneNode(true), rel248Sheet.cloneNode(true), rel39Sheet.cloneNode(true)];
    for (var i = 0; i < groupSheets.length; i++) {
        clones.push(groupSheets[i].cloneNode(true));
    }

    clones.forEach(function (sheet) {
        sheet.querySelectorAll(".htBoardPrintBar").forEach(function (element) {
            element.remove();
        });
    });

    var css =
        '<style>' +
        '@page { size: A4 landscape; margin: 10mm; }' +
        'html, body { margin: 0; padding: 0; }' +
        'body { -webkit-print-color-adjust: exact; print-color-adjust: exact; }' +
        '.htBoardSheet { box-sizing: border-box; width: 277mm; height: 185mm; ' +
        'margin: 0 auto; padding: 0; border: 0; box-shadow: none; ' +
        'break-after: page; break-inside: avoid; display: flex; ' +
        'flex-direction: column; }' +
        '.htBoardSheet:last-child { break-after: auto; }' +
        '.htBoardSheetTitle { font-family: Arial, sans-serif; font-weight: bold; ' +
        'font-size: 14pt; text-align: center; margin: 0 0 3mm; }' +
        '.htBoardSheetNote { font-family: Arial, sans-serif; font-size: 10pt; ' +
        'line-height: 1.4; text-align: center; margin-top: 3mm; }' +
        '.htBoardMultiplicationTableSheet { display: block; padding: 0 4mm; }' +
        '.htBoardMultTable { border-collapse: collapse; font-family: Arial, sans-serif; ' +
        'font-size: 13pt; margin: 6mm auto; table-layout: fixed; width: 100%; }' +
        '.htBoardMultTable th, .htBoardMultTable td { border: 1px solid #b49b6e; ' +
        'padding: 1.5mm 0; text-align: center; white-space: nowrap; }' +
        '.htBoardMultTable thead th { background: #f4ead7; color: #3b2a1d; }' +
        '.htBoardMultTable tbody th { background: #fbf5e8; color: #3b2a1d; }' +
        '.htBoardMultTable tr.htBoardMultBasis th, ' +
        '.htBoardMultTable tr.htBoardMultBasis td, ' +
        '.htBoardMultTable .htBoardMultBasisCol { background: #e6f4f8; }' +
        '.htBoardRelTable { font-size: 10pt; margin: 6mm auto; }' +
        '.htBoardRelTable th, .htBoardRelTable td { white-space: normal; ' +
        'overflow-wrap: anywhere; font-size: 10pt; }' +
        '.htBoardRelDoubled { background: #e6f4f8; color: #3b2a1d; }' +
        '.htBoardMultGroupsSheet { display: block; padding: 0 4mm; }' +
        '.htBoardMultGroupsTable { display: flex; flex-direction: column; }' +
        '.htBoardMultGroupsRow { display: flex; align-items: center; gap: 2mm; ' +
        'height: 14mm; }' +
        '.htBoardMultGroupsLabel { flex: 0 0 24mm; font-family: Arial, sans-serif; ' +
        'font-size: 9pt; font-weight: bold; color: #3b2a1d; white-space: nowrap; }' +
        '.htBoardMultGroupsGroups { flex: 1 1 auto; display: grid; min-width: 0; ' +
        'grid-template-columns: repeat(' + HT_BOARD_MULT_GROUPS_CARDS_PER_ROW + ', minmax(0, 1fr)); ' +
        'gap: 1mm; align-items: center; }' +
        '.htBoardMultGroupsGroup { box-sizing: border-box; border: 1px dashed #8a6a4a; ' +
        'border-radius: 1mm; padding: 0.3mm; background: #fffdf8; ' +
        'font-size: var(--htmtg-size, 10pt); line-height: 1.1; text-align: center; ' +
        'overflow-wrap: anywhere; min-height: 9mm; display: flex; ' +
        'align-items: center; justify-content: center; }' +
        '</style>';

    var html = '<!DOCTYPE html><html><head><meta charset="utf-8">' + css +
        '</head><body>' + clones.map(function (sheet) {
            return sheet.outerHTML;
        }).join('') + '</body></html>';

    return htBoardMultGroupsPrintHTML(html);
}

function htLoadContent() {
    htBoardMultGroupsInitOnline();
    htBoardMultGroupsBuild();

    // The renderer wraps block content in <p> elements, which leaves empty
    // paragraphs around each printable sheet; remove them for the sheets only.
    $("#page_data .htBoardSheet").each(function () {
        $(this).parent().children("p:empty").remove();
    });

    htWriteNavigation();

    return false;
}
