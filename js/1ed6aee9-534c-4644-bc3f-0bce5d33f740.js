// SPDX-License-Identifier: GPL-3.0-or-later

// Printable multiplication groups — Times table board game
// (content 1ed6aee9-534c-4644-bc3f-0bce5d33f740).
//
// The online part follows the multiplication-table pages created by
// htWriteMultiplicationTable in ht_math.js: the multiplications are listed on
// one side and the groups of objects are drawn on the other while the reader
// hovers over a product. On paper, every table (0 to 10) of every UTF-8 object
// listed in htMultiplicationTableObjects gets its own group sheet. Each sheet
// has ten rows: the first row has one group, the second row has two groups,
// and so on up to ten groups, so the reader can count the groups and the
// objects inside every group.

var HT_BOARD_MULT_GROUPS_MIN_TABLE = 0;
var HT_BOARD_MULT_GROUPS_MAX_TABLE = 10;
var HT_BOARD_MULT_GROUPS_MAX_MULTIPLIER = 10;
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

// Returns the plain emoji of one object. The group sheets repeat this text,
// so they stay light in the DOM even when a row holds ten groups of ten objects.
function htBoardMultGroupsObject(index) {
    if (typeof htMultiplicationTableObjects !== "undefined" &&
        index >= 0 && index < htMultiplicationTableObjects.length) {
        return htMultiplicationTableObjects[index].option;
    }
    return HT_BOARD_MULT_GROUPS_FALLBACK_OBJECT;
}

// Width of the widest row inside a printed sheet, in millimetres: the A4
// landscape sheet is 277mm wide, minus the 8mm side padding, the 32mm label
// and the 2mm gap between the label and the groups. The 0.96 factor keeps a
// small margin, because the emoji shapes are not all equally wide.
var HT_BOARD_MULT_GROUPS_ROW_MM = 235;
var HT_BOARD_MULT_GROUPS_GROUP_EXTRA_MM = 1.13;
var HT_BOARD_MULT_GROUPS_GAP_MM = 1;
var HT_BOARD_MULT_GROUPS_SAFETY = 0.96;
// Emoji width per point of font size, relative to a 100px measurement. One
// point is 1/72 inch, so 100px (96 CSS pixels per inch) must be converted to
// millimetres per point.
var HT_BOARD_MULT_GROUPS_MM_PER_PT = 25.4 / 72;
var HT_BOARD_MULT_GROUPS_WIDTH_CACHE = {};

// Measures how wide one emoji is when it is drawn at 100px. Canvas uses the
// same emoji fallback font as the page, so the size computed below adapts to
// the actual glyph instead of assuming a fixed advance width.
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

// The emoji size shrinks as the table grows, so ten groups of ten objects stay
// on one line inside the A4 landscape sheet. The size is computed from the real
// glyph width, because some emoji are wider than others.
function htBoardMultGroupsFontSize(icon, tableValue) {
    if (tableValue <= 0) {
        return 12;
    }

    var groups = HT_BOARD_MULT_GROUPS_MAX_MULTIPLIER;
    var available = HT_BOARD_MULT_GROUPS_ROW_MM -
        groups * HT_BOARD_MULT_GROUPS_GROUP_EXTRA_MM -
        (groups - 1) * HT_BOARD_MULT_GROUPS_GAP_MM;
    var iconWidthMmPerPoint = htBoardMultGroupsIconWidth(icon) / 100 * HT_BOARD_MULT_GROUPS_MM_PER_PT;
    var size = (available * HT_BOARD_MULT_GROUPS_SAFETY) /
        (groups * tableValue * iconWidthMmPerPoint);

    if (size > 12) {
        size = 12;
    }
    if (size < 3.5) {
        size = 3.5;
    }
    return Math.round(size * 10) / 10;
}

// Draws "multiplier" groups, each holding "tableValue" objects. A table of zero
// still draws its empty groups, because "three groups of zero" is an idea worth
// seeing. The objects of one group are a single text run, so a whole sheet adds
// only one element per group to the page.
function htBoardMultGroupsGroupsHTML(tableValue, multiplier, icon) {
    if (multiplier <= 0) {
        return "<span class=\"htBoardMultGroupsEmpty\">—</span>";
    }

    var group = "";
    if (tableValue > 0) {
        for (var i = 0; i < tableValue; i++) {
            group += icon;
        }
    }

    var groups = "";
    for (var g = 0; g < multiplier; g++) {
        groups += "<span class=\"htBoardMultGroupsGroup\">" + group + "</span>";
    }
    return groups;
}

function htBoardMultGroupsRowHTML(tableValue, multiplier, icon) {
    var product = tableValue * multiplier;
    return "<div class=\"htBoardMultGroupsRow\">" +
        "<div class=\"htBoardMultGroupsLabel\">" + tableValue + " × " + multiplier + " = " + product + "</div>" +
        "<div class=\"htBoardMultGroupsGroups\">" +
        htBoardMultGroupsGroupsHTML(tableValue, multiplier, icon) +
        "</div></div>";
}

function htBoardMultGroupsSheetHTML(objectIndex, tableValue) {
    var icon = htBoardMultGroupsObject(objectIndex);
    var rows = "";
    for (var i = 1; i <= HT_BOARD_MULT_GROUPS_MAX_MULTIPLIER; i++) {
        rows += htBoardMultGroupsRowHTML(tableValue, i, icon);
    }

    return "<div class=\"htBoardSheet htBoardMultGroupsSheet\" data-object=\"" + objectIndex +
        "\" data-table=\"" + tableValue + "\" style=\"--htmtg-size: " +
        htBoardMultGroupsFontSize(icon, tableValue) + "pt;\">" +
        "<div class=\"htBoardSheetTitle\">" + icon + " &middot; " + tableValue +
        " × 1 … " + tableValue + " × " + HT_BOARD_MULT_GROUPS_MAX_MULTIPLIER +
        "</div>" +
        "<div class=\"htBoardMultGroupsTable\">" + rows + "</div></div>";
}

// Builds all sheets in object order, so every object has its eleven tables
// together and can be printed as one contiguous page range.
function htBoardMultGroupsBuild() {
    var target = document.getElementById("htBoardMultGroups");
    if (!target) {
        return;
    }

    var objectCount = (typeof htMultiplicationTableObjects !== "undefined") ?
        htMultiplicationTableObjects.length : 1;
    var html = "";
    for (var o = 0; o < objectCount; o++) {
        for (var t = HT_BOARD_MULT_GROUPS_MIN_TABLE; t <= HT_BOARD_MULT_GROUPS_MAX_TABLE; t++) {
            html += htBoardMultGroupsSheetHTML(o, t);
        }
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
    for (var t = HT_BOARD_MULT_GROUPS_MIN_TABLE; t <= HT_BOARD_MULT_GROUPS_MAX_TABLE; t++) {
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

function htBoardMultGroupsPrintParts() {
    var tableSheet = document.getElementById("htBoardMultTableSheet");
    var groupSheets = document.querySelectorAll(".htBoardMultGroupsSheet");
    if (!tableSheet || groupSheets.length === 0) {
        return false;
    }

    var clones = [tableSheet.cloneNode(true)];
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
        '.htBoardMultGroupsSheet { display: block; padding: 0 4mm; }' +
        '.htBoardMultGroupsTable { display: flex; flex-direction: column; }' +
        '.htBoardMultGroupsRow { display: flex; align-items: center; gap: 2mm; ' +
        'height: 15.5mm; }' +
        '.htBoardMultGroupsLabel { flex: 0 0 32mm; font-family: Arial, sans-serif; ' +
        'font-size: 9pt; font-weight: bold; color: #3b2a1d; white-space: nowrap; }' +
        '.htBoardMultGroupsGroups { flex: 1 1 auto; display: grid; ' +
        'grid-template-columns: repeat(' + HT_BOARD_MULT_GROUPS_MAX_MULTIPLIER + ', minmax(0, 1fr)); ' +
        'gap: 1mm; align-items: center; min-width: 0; }' +
        '.htBoardMultGroupsGroup { box-sizing: border-box; border: 1px dashed #8a6a4a; ' +
        'border-radius: 1mm; padding: 0.3mm 0.5mm; background: #fffdf8; ' +
        'font-size: var(--htmtg-size, 10pt); line-height: 1.1; text-align: center; ' +
        'overflow-wrap: anywhere; }' +
        '.htBoardMultGroupsEmpty { font-family: Arial, sans-serif; font-size: 10pt; ' +
        'color: #8a6a4a; }' +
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
