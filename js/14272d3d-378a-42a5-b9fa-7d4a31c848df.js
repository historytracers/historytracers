// SPDX-License-Identifier: GPL-3.0-or-later

//
// Schyoty (счёты) with a quarter wire and three decimal wires.
// The board keeps the wire-and-knot design of the Schyoty practice:
// every wire is a row of knot positions, and the active knots are the
// ones that have been moved to the counting side.
//

var htKnotsAbacusState = null;

var htKnotsAbacusRows = [
    { key: "thousands",   label: "txt_thousands",   max: 10 },
    { key: "hundreds",    label: "txt_hundreds",    max: 10 },
    { key: "tens",        label: "txt_tens",        max: 10 },
    { key: "units",       label: "txt_units",       max: 10 },
    { key: "quarters",    label: "txt_quarters",    max: 4 },
    { key: "tenths",      label: "txt_tenths",      max: 10 },
    { key: "hundredths",  label: "txt_hundredths",  max: 10 },
    { key: "thousandths", label: "txt_thousandths", max: 10 }
];

function htKnotsAbacusText(id) {
    var element = document.getElementById(id);
    return element ? element.innerHTML : "";
}

function htKnotsAbacusFill(template, values) {
    var result = template;
    for (var key in values) {
        if (Object.prototype.hasOwnProperty.call(values, key)) {
            result = result.split("{" + key + "}").join(values[key]);
        }
    }
    return result;
}

function htKnotsAbacusPad(number) {
    var text = String(number);
    while (text.length < 3) {
        text = "0" + text;
    }
    return text;
}

function htKnotsAbacusTotalText(value) {
    var text = value.toFixed(3).replace(/0+$/, "").replace(/\.$/, "");
    return text === "-0" ? "0" : text;
}

function htKnotsAbacusRowValue(row) {
    var count = htKnotsAbacusState[row.key];

    if (row.key === "quarters") {
        return count === 4 ? htKnotsAbacusText("txt_quartersFull") : count + "/4";
    }

    return String(count);
}

function htKnotsAbacusCellLabel(row, index) {
    if (row.key === "quarters") {
        return (index + 1) + "/4";
    }
    return String(index + 1);
}

function htKnotsAbacusBuildGrid() {
    var html = "";

    for (var r = 0; r < htKnotsAbacusRows.length; r++) {
        var row = htKnotsAbacusRows[r];
        var cells = "";

        for (var i = 0; i < row.max; i++) {
            cells += '<span class="htKnotsCell" data-knots-row="' + row.key +
                     '" data-knots-index="' + i + '"><span class="htKnotsKnot">' +
                     htKnotsAbacusCellLabel(row, i) + "</span></span>";
        }

        html += '<span class="htKnotsRowLabel">' + htKnotsAbacusText(row.label) + "</span>" +
                '<button type="button" class="htKnotsBtn" data-knots-row="' + row.key +
                '" data-knots-delta="-1" aria-label="− ' + htKnotsAbacusText(row.label) + '">−</button>' +
                '<span class="htKnotsTrack">' + cells + "</span>" +
                '<button type="button" class="htKnotsBtn" data-knots-row="' + row.key +
                '" data-knots-delta="1" aria-label="+ ' + htKnotsAbacusText(row.label) + '">+</button>' +
                '<span class="htKnotsRowValue">' + htKnotsAbacusRowValue(row) + "</span>";
    }

    document.getElementById("htKnotsAbacusGrid").innerHTML = html;
}

function htKnotsAbacusRender() {
    var cells = document.querySelectorAll("#htKnotsAbacusGrid .htKnotsCell");

    for (var c = 0; c < cells.length; c++) {
        var cell = cells[c];
        var key = cell.getAttribute("data-knots-row");
        var index = parseInt(cell.getAttribute("data-knots-index"), 10);
        var active = index < htKnotsAbacusState[key];
        cell.className = active ? "htKnotsCell htKnotsCellActive" : "htKnotsCell";
        cell.setAttribute("aria-pressed", active ? "true" : "false");
    }

    var values = document.querySelectorAll("#htKnotsAbacusGrid .htKnotsRowValue");
    for (var v = 0; v < values.length; v++) {
        values[v].innerHTML = htKnotsAbacusRowValue(htKnotsAbacusRows[v]);
    }

    var whole = htKnotsAbacusState.thousands * 1000 +
                htKnotsAbacusState.hundreds * 100 +
                htKnotsAbacusState.tens * 10 +
                htKnotsAbacusState.units +
                (htKnotsAbacusState.quarters === 4 ? 1 : 0);
    var quarter = htKnotsAbacusState.quarters % 4;
    var decimals = htKnotsAbacusState.tenths * 100 +
                   htKnotsAbacusState.hundredths * 10 +
                   htKnotsAbacusState.thousandths;
    var total = whole + quarter / 4 + decimals / 1000;

    var template = htKnotsAbacusText("txt_readout");
    var readout = htKnotsAbacusFill(template, {
        whole: String(whole),
        quarter: quarter + "/4",
        decimal: "0." + htKnotsAbacusPad(decimals),
        total: htKnotsAbacusTotalText(total)
    });

    document.getElementById("htKnotsAbacusReadout").innerHTML = readout;
}

function htKnotsAbacusSet(key, value) {
    var row = null;

    for (var r = 0; r < htKnotsAbacusRows.length; r++) {
        if (htKnotsAbacusRows[r].key === key) {
            row = htKnotsAbacusRows[r];
            break;
        }
    }

    if (!row) {
        return;
    }

    if (value < 0) {
        value = 0;
    } else if (value > row.max) {
        value = row.max;
    }

    htKnotsAbacusState[key] = value;
    htKnotsAbacusRender();
}

function htKnotsAbacusBindEvents() {
    $("#htKnotsAbacusGrid").on("click", ".htKnotsBtn", function() {
        var key = $(this).attr("data-knots-row");
        var delta = parseInt($(this).attr("data-knots-delta"), 10);
        htKnotsAbacusSet(key, htKnotsAbacusState[key] + delta);
    });

    $("#htKnotsAbacusGrid").on("click", ".htKnotsCell", function() {
        var key = $(this).attr("data-knots-row");
        var index = parseInt($(this).attr("data-knots-index"), 10);
        htKnotsAbacusSet(key, index + 1);
    });

    $("#htKnotsAbacusReset").on("click", function() {
        for (var i = 0; i < htKnotsAbacusRows.length; i++) {
            htKnotsAbacusState[htKnotsAbacusRows[i].key] = 0;
        }
        htKnotsAbacusRender();
    });
}

// ----- Original Schyoty practice controller (kept for the copied text) -----
// ----- Horizontal Schyoty (счёты) Abacus Controller -----
var htQuarterSchyotyController = {};

htQuarterSchyotyController.ROWS = 9;
htQuarterSchyotyController.BEADS_PER_ROW = 10;

function htQuarterSchyotyInitState() {
    htQuarterSchyotyController.state = [];
    for (let r = 0; r < htQuarterSchyotyController.ROWS; r++) {
        htQuarterSchyotyController.state.push(0);
    }
}

function htQuarterSchyotyComputeLayout() {
    const cvs = htQuarterSchyotyController.canvas;
    if (!cvs) return;
    htQuarterSchyotyController.W = cvs.width;
    htQuarterSchyotyController.H = cvs.height;

    // Landscape board with compact rows, matching the Schyoty layout in
    // f91d9720-3085-4e71-ae5d-7e7cf6b7b7b2 and the chosen-number game.
    const topMargin = 20;
    const bottomMargin = 30;
    const wireL = 14;
    const wireR = htQuarterSchyotyController.W - wireL;
    htQuarterSchyotyController.wireL = wireL;
    htQuarterSchyotyController.wireR = wireR;

    const rowSp = (htQuarterSchyotyController.H - topMargin - bottomMargin) / (htQuarterSchyotyController.ROWS - 1);
    htQuarterSchyotyController.rowSp = rowSp;
    htQuarterSchyotyController.rowY = [];
    for (let r = 0; r < htQuarterSchyotyController.ROWS; r++) {
        htQuarterSchyotyController.rowY.push(htQuarterSchyotyController.H - bottomMargin - r * rowSp);
    }

    const beadSpace = (wireR - wireL) / (htQuarterSchyotyController.BEADS_PER_ROW + 1);
    let rMax = Math.min(beadSpace * 0.4, rowSp * 0.4, 18);
    rMax = Math.max(rMax, 8);
    htQuarterSchyotyController.beadR = rMax;
    htQuarterSchyotyController.beadStep = rMax * 2;

    htQuarterSchyotyController.activeX0 = wireL + rMax + 2;
    htQuarterSchyotyController.inactiveX0 = wireR - rMax - 2;
}

function htQuarterSchyotyTotalValue() {
    let v = 0;
    for (let r = 0; r < htQuarterSchyotyController.ROWS; r++) {
        v += htQuarterSchyotyController.state[r] * Math.pow(10, r);
    }
    return v;
}

function htQuarterSchyotyUpdateDisplay() {
    const sp = document.getElementById('schyotyValue');
    if (sp) sp.innerText = htQuarterSchyotyTotalValue().toString();

    const cmp = document.getElementById('schyotyCMP');
    if (!cmp) return;

    const val = htQuarterSchyotyTotalValue();
    const target = cmp.innerText.trim();
    const sv = document.getElementById('schyotySuccess');
    const fb = document.getElementById('feedbackArea');

    if (val.toString() === target) {
        if (sv) { sv.style.display = 'inline'; sv.style.visibility = 'visible'; }
        if (fb) {
            const isFinal = htQuarterSchyotyController.currentTargetLevel === htQuarterSchyotyController.ROWS - 1;
            const msg = document.getElementById(isFinal ? 'txt_finalLevelMessage' : 'txt_congratsMessage');
            if (msg) {
                fb.innerHTML = '<div class="congrats">' + msg.innerHTML.replace('{number}', target) + '</div>';
            }
        }
    } else {
        if (sv) { sv.style.display = 'none'; sv.style.visibility = 'hidden'; }
        if (fb) fb.innerHTML = '';
    }
}

function htQuarterSchyotyRender() {
    const ctx = htQuarterSchyotyController.ctx;
    if (!ctx) return;
    const W = htQuarterSchyotyController.W;
    const H = htQuarterSchyotyController.H;

    ctx.clearRect(0, 0, W, H);

    ctx.fillStyle = '#fef5e0';
    ctx.fillRect(0, 0, W, H);

    ctx.globalAlpha = 0.07;
    for (let i = 0; i < 50; i++) {
        ctx.beginPath();
        ctx.moveTo(0, i * 9);
        ctx.lineTo(W, i * 9 + 3);
        ctx.strokeStyle = '#c8b280';
        ctx.lineWidth = 1;
        ctx.stroke();
    }
    ctx.globalAlpha = 1;

    ctx.strokeStyle = '#b48b5a';
    ctx.lineWidth = 2;
    ctx.strokeRect(2, 2, W - 4, H - 4);
    ctx.strokeStyle = '#f9eec7';
    ctx.lineWidth = 1.5;
    ctx.strokeRect(5, 5, W - 10, H - 10);

    for (let r = 0; r < htQuarterSchyotyController.ROWS; r++) {
        htQuarterSchyotyDrawRow(r, ctx);
    }
}

function htQuarterSchyotyDrawRow(r, ctx) {
    const y = htQuarterSchyotyController.rowY[r];

    ctx.beginPath();
    ctx.moveTo(htQuarterSchyotyController.wireL, y);
    ctx.lineTo(htQuarterSchyotyController.wireR, y);
    ctx.strokeStyle = '#b08054';
    ctx.lineWidth = 2;
    ctx.stroke();
    ctx.strokeStyle = '#e9c48b';
    ctx.lineWidth = 1;
    ctx.stroke();

    const cnt = htQuarterSchyotyController.state[r];

    for (let p = 0; p < cnt; p++) {
        const x = htQuarterSchyotyController.activeX0 + p * htQuarterSchyotyController.beadStep;
        htQuarterSchyotyDrawBead(ctx, x, y, true, p);
    }

    for (let p = 0; p < htQuarterSchyotyController.BEADS_PER_ROW - cnt; p++) {
        const x = htQuarterSchyotyController.inactiveX0 - p * htQuarterSchyotyController.beadStep;
        htQuarterSchyotyDrawBead(ctx, x, y, false, 9 - p);
    }

    ctx.fillStyle = '#3a2a1a';
    ctx.font = 'bold 11px monospace';
    ctx.textAlign = 'left';
    ctx.textBaseline = 'middle';
    ctx.fillText(cnt.toString(), htQuarterSchyotyController.wireL + 3, y - htQuarterSchyotyController.rowSp * 0.28);
}

function htQuarterSchyotyDrawBead(ctx, x, y, active, idx) {
    const r = htQuarterSchyotyController.beadR;
    const isSpecial = idx === 4 || idx === 5;
    ctx.shadowBlur = active ? 3 : 1;
    ctx.shadowColor = 'rgba(0,0,0,0.25)';

    const grad = ctx.createRadialGradient(x - r * 0.3, y - r * 0.3, r * 0.1, x, y, r);
    if (isSpecial) {
        grad.addColorStop(0, active ? '#d0d0d0' : '#a0a0a0');
        grad.addColorStop(1, active ? '#808080' : '#606060');
    } else if (active) {
        grad.addColorStop(0, '#f5c860');
        grad.addColorStop(1, '#b08030');
    } else {
        grad.addColorStop(0, '#d4bc98');
        grad.addColorStop(1, '#8a7050');
    }

    ctx.beginPath();
    ctx.arc(x, y, r, 0, Math.PI * 2);
    ctx.fillStyle = grad;
    ctx.fill();
    ctx.shadowBlur = 0;
    ctx.strokeStyle = isSpecial ? (active ? '#3a3a3a' : '#2a2a2a') : (active ? '#6a4a1a' : '#5a4030');
    ctx.lineWidth = active ? 1.5 : 1;
    ctx.stroke();
    ctx.beginPath();
    ctx.arc(x - r * 0.25, y - r * 0.25, r * 0.25, 0, Math.PI * 2);
    if (isSpecial) {
        ctx.fillStyle = active ? 'rgba(230,230,230,0.6)' : 'rgba(180,180,180,0.35)';
    } else {
        ctx.fillStyle = active ? 'rgba(255,235,190,0.6)' : 'rgba(240,225,205,0.35)';
    }
    ctx.fill();
}

function htQuarterSchyotyHitTest(mx, my) {
    const r = htQuarterSchyotyController.beadR;

    // Find the row nearest the click first, so a click can only select one row.
    let row = -1;
    let nearest = Infinity;
    for (let i = 0; i < htQuarterSchyotyController.ROWS; i++) {
        const d = Math.abs(my - htQuarterSchyotyController.rowY[i]);
        if (d < nearest) {
            nearest = d;
            row = i;
        }
    }
    if (row < 0 || nearest > r + 10) return null;

    const cnt = htQuarterSchyotyController.state[row];

    for (let p = 0; p < cnt; p++) {
        const x = htQuarterSchyotyController.activeX0 + p * htQuarterSchyotyController.beadStep;
        if (Math.abs(mx - x) < r + 5) return { row, pos: p, side: 'active' };
    }

    for (let p = 0; p < htQuarterSchyotyController.BEADS_PER_ROW - cnt; p++) {
        const x = htQuarterSchyotyController.inactiveX0 - p * htQuarterSchyotyController.beadStep;
        if (Math.abs(mx - x) < r + 5) return { row, pos: p, side: 'inactive' };
    }
    return null;
}

function htQuarterSchyotyToggle(hit) {
    const cnt = htQuarterSchyotyController.state[hit.row];
    if (hit.side === 'active') {
        htQuarterSchyotyController.state[hit.row] = hit.pos;
    } else {
        htQuarterSchyotyController.state[hit.row] = htQuarterSchyotyController.BEADS_PER_ROW - hit.pos;
    }
    htQuarterSchyotyRender();
    htQuarterSchyotyUpdateDisplay();
}

function htQuarterSchyotyReset() {
    for (let r = 0; r < htQuarterSchyotyController.ROWS; r++) {
        htQuarterSchyotyController.state[r] = 0;
    }
    const fb = document.getElementById('feedbackArea');
    if (fb) fb.innerHTML = '';
    const cmp = document.getElementById('schyotyCMP');
    if (cmp) {
        const sv = document.getElementById('schyotySuccess');
        if (sv) { sv.style.display = 'none'; sv.style.visibility = 'hidden'; }
        htQuarterSchyotyFillGame();
    }
    htQuarterSchyotyRender();
    htQuarterSchyotyUpdateDisplay();
}

function htQuarterSchyotyFillGame() {
    const cmp = document.getElementById('schyotyCMP');
    if (!cmp) return;

    const sv = document.getElementById('schyotySuccess');
    if (sv) { sv.style.display = 'none'; sv.style.visibility = 'hidden'; }

    const lvl = htQuarterSchyotyController.gameLvl || 0;
    htQuarterSchyotyController.currentTargetLevel = lvl;
    const minV = Math.pow(10, lvl);
    const maxV = Math.pow(10, lvl + 1) - 1;
    cmp.innerText = Math.floor(Math.random() * (maxV - minV + 1)) + minV;

    htQuarterSchyotyController.gameLvl = lvl + 1;
    if (htQuarterSchyotyController.gameLvl >= htQuarterSchyotyController.ROWS) htQuarterSchyotyController.gameLvl = 0;
}

function htQuarterSchyotyHandleClick(e) {
    const cvs = htQuarterSchyotyController.canvas;
    if (!cvs) return;
    const rect = cvs.getBoundingClientRect();
    const sx = cvs.width / rect.width;
    const sy = cvs.height / rect.height;
    let cx, cy;
    if (e.touches) {
        cx = e.touches[0].clientX;
        cy = e.touches[0].clientY;
        e.preventDefault();
    } else {
        cx = e.clientX;
        cy = e.clientY;
    }
    const hit = htQuarterSchyotyHitTest((cx - rect.left) * sx, (cy - rect.top) * sy);
    if (hit) htQuarterSchyotyToggle(hit);
}

function htQuarterSchyotyBindEvents() {
    const cvs = htQuarterSchyotyController.canvas;
    if (!cvs) return;
    cvs.addEventListener('click', htQuarterSchyotyHandleClick);
    cvs.addEventListener('touchstart', htQuarterSchyotyHandleClick, { passive: false });

    const rb = document.getElementById('schyotyResetBtn');
    if (rb) rb.addEventListener('click', htQuarterSchyotyReset);

    window.addEventListener('resize', function () {
        htQuarterSchyotyComputeLayout();
        htQuarterSchyotyRender();
    });
}

function htQuarterSchyotyInit() {
    htQuarterSchyotyController.currentTargetLevel = 0;
    htQuarterSchyotyController.canvas = document.getElementById('schyotyCanvas');
    if (!htQuarterSchyotyController.canvas) return;
    htQuarterSchyotyController.ctx = htQuarterSchyotyController.canvas.getContext('2d');
    if (!htQuarterSchyotyController.ctx) return;

    const cols = document.getElementById('schyotyCols');
    if (cols) {
        const v = parseInt(cols.innerText);
        if (!isNaN(v) && v > 0) htQuarterSchyotyController.ROWS = Math.min(v, 12);
    }

    htQuarterSchyotyInitState();
    htQuarterSchyotyComputeLayout();
    htQuarterSchyotyBindEvents();
    htQuarterSchyotyRender();
    htQuarterSchyotyFillGame();
    htQuarterSchyotyUpdateDisplay();
}

function htQuarterSchyotyLoadContent() {
    htQuarterSchyotyController.gameLvl = 0;
    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', htQuarterSchyotyInit);
    } else {
        htQuarterSchyotyInit();
    }
}

function htLoadContent() {
    htWriteNavigation();

    htSetImageSrc("abacus", "images/BritishMuseum/289044001.jpg");
    htSetImageSrc("imgQuarterAbacus", "images/BritishMuseum/289044001.jpg");
    htQuarterSchyotyLoadContent();

    htKnotsAbacusState = {
        thousands: 0,
        hundreds: 0,
        tens: 0,
        units: 0,
        quarters: 0,
        tenths: 0,
        hundredths: 0,
        thousandths: 0
    };

    $("#htKnotsAbacusTitle").html(htKnotsAbacusText("txt_knotsTitle"));
    $("#htKnotsAbacusIntro").html(htKnotsAbacusText("txt_knotsIntro"));
    $("#htKnotsAbacusValueLabel").html(htKnotsAbacusText("txt_valueLabel"));
    $("#htKnotsAbacusReset").html(htKnotsAbacusText("txt_reset"));

    htKnotsAbacusBuildGrid();
    htKnotsAbacusRender();
    htKnotsAbacusBindEvents();

    return false;
}
