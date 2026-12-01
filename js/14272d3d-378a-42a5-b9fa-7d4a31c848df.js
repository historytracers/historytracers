// SPDX-License-Identifier: GPL-3.0-or-later

//
// Schyoty (счёты) practice board with a quarter wire and three decimal wires.
// Rows are stored from the bottom up: thousandths, hundredths, tenths,
// quarters, units, tens, and the remaining whole-number orders.
//

var htQuarterSchyotyController = {};

htQuarterSchyotyController.ROWS = 13;
htQuarterSchyotyController.LEVELS = 5;
htQuarterSchyotyController.BEADS = [10, 10, 10, 4, 10, 10, 10, 10, 10, 10, 10, 10, 10];
htQuarterSchyotyController.LABELS = [
    "txt_schyotyThousandths",
    "txt_schyotyHundredths",
    "txt_schyotyTenths",
    "txt_schyotyQuarters",
    "txt_schyotyUnits",
    "txt_schyotyTens",
    "txt_schyotyHundreds",
    "txt_schyotyThousands",
    "txt_schyotyTenThousands",
    "txt_schyotyHundredThousands",
    "txt_schyotyMillions",
    "txt_schyotyTenMillions",
    "txt_schyotyHundredMillions"
];

function htQuarterSchyotyText(id) {
    var element = document.getElementById(id);
    if (!element) return "";
    return element.textContent || element.innerText || element.innerHTML;
}

function htQuarterSchyotyFormatThousandths(value) {
    var sign = value < 0 ? "-" : "";
    var abs = Math.abs(value);
    var whole = Math.floor(abs / 1000);
    var frac = String(abs % 1000).padStart(3, "0").replace(/0+$/, "");
    return sign + String(whole) + (frac ? "." + frac : "");
}

function htQuarterSchyotyInitState() {
    htQuarterSchyotyController.state = [];
    for (var r = 0; r < htQuarterSchyotyController.ROWS; r++) {
        htQuarterSchyotyController.state.push(0);
    }
}

function htQuarterSchyotyComputeLayout() {
    var cvs = htQuarterSchyotyController.canvas;
    if (!cvs) return;
    htQuarterSchyotyController.W = cvs.width;
    htQuarterSchyotyController.H = cvs.height;

    var topMargin = 24;
    var bottomMargin = 30;
    var wireL = 14;
    var wireR = htQuarterSchyotyController.W - wireL;
    htQuarterSchyotyController.wireL = wireL;
    htQuarterSchyotyController.wireR = wireR;

    var rowSp = (htQuarterSchyotyController.H - topMargin - bottomMargin) /
                (htQuarterSchyotyController.ROWS - 1);
    htQuarterSchyotyController.rowSp = rowSp;
    htQuarterSchyotyController.rowY = [];
    for (var r = 0; r < htQuarterSchyotyController.ROWS; r++) {
        htQuarterSchyotyController.rowY.push(
            htQuarterSchyotyController.H - bottomMargin - r * rowSp
        );
    }

    var beadSpace = (wireR - wireL) / 11;
    var radius = Math.min(beadSpace * 0.4, rowSp * 0.4, 18);
    radius = Math.max(radius, 8);
    htQuarterSchyotyController.beadR = radius;
    htQuarterSchyotyController.beadStep = radius * 2;

    htQuarterSchyotyController.activeX0 = wireL + radius + 2;
    htQuarterSchyotyController.inactiveX0 = wireR - radius - 2;
}

function htQuarterSchyotyTotalThousandths() {
    var total = 0;
    for (var r = 4; r < htQuarterSchyotyController.ROWS; r++) {
        total += htQuarterSchyotyController.state[r] *
                 Math.pow(10, r - 4) * 1000;
    }
    total += htQuarterSchyotyController.state[3] * 250;
    total += htQuarterSchyotyController.state[2] * 100;
    total += htQuarterSchyotyController.state[1] * 10;
    total += htQuarterSchyotyController.state[0];
    return total;
}

function htQuarterSchyotyUpdateDisplay() {
    var value = htQuarterSchyotyFormatThousandths(
        htQuarterSchyotyController.totalThousandths
    );
    var sp = document.getElementById("schyotyValue");
    if (sp) sp.innerText = value;

    var cmp = document.getElementById("schyotyCMP");
    if (!cmp) return;

    var sv = document.getElementById("schyotySuccess");
    var fb = document.getElementById("feedbackArea");

    // Use the target text computed by htQuarterSchyotyFillGame rather than
    // reading it back from the DOM: DOM text must not be reinterpreted as
    // HTML when it is inserted into the success message below.
    var targetText = htQuarterSchyotyController.currentTargetText;
    if (value === targetText) {
        if (sv) {
            sv.style.display = "inline";
            sv.style.visibility = "visible";
        }
        if (fb) {
            var isFinal = htQuarterSchyotyController.currentTargetLevel ===
                          htQuarterSchyotyController.LEVELS - 1;
            var msg = document.getElementById(
                isFinal ? "txt_finalLevelMessage" : "txt_congratsMessage"
            );
            if (msg) {
                fb.innerHTML = '<div class="congrats">' +
                    msg.innerHTML.replace("{number}", targetText) +
                    "</div>";
            }
        }
    } else {
        if (sv) {
            sv.style.display = "none";
            sv.style.visibility = "hidden";
        }
        if (fb) fb.innerHTML = "";
    }
}

function htQuarterSchyotyRender() {
    var ctx = htQuarterSchyotyController.ctx;
    if (!ctx) return;
    var W = htQuarterSchyotyController.W;
    var H = htQuarterSchyotyController.H;

    ctx.clearRect(0, 0, W, H);
    ctx.fillStyle = "#fef5e0";
    ctx.fillRect(0, 0, W, H);

    ctx.globalAlpha = 0.07;
    for (var i = 0; i < 62; i++) {
        ctx.beginPath();
        ctx.moveTo(0, i * 9);
        ctx.lineTo(W, i * 9 + 3);
        ctx.strokeStyle = "#c8b280";
        ctx.lineWidth = 1;
        ctx.stroke();
    }
    ctx.globalAlpha = 1;

    ctx.strokeStyle = "#b48b5a";
    ctx.lineWidth = 2;
    ctx.strokeRect(2, 2, W - 4, H - 4);
    ctx.strokeStyle = "#f9eec7";
    ctx.lineWidth = 1.5;
    ctx.strokeRect(5, 5, W - 10, H - 10);

    var dividerY = (htQuarterSchyotyController.rowY[3] +
                    htQuarterSchyotyController.rowY[4]) / 2;
    ctx.beginPath();
    ctx.moveTo(htQuarterSchyotyController.wireL, dividerY);
    ctx.lineTo(htQuarterSchyotyController.wireR, dividerY);
    ctx.strokeStyle = "rgba(138, 107, 63, 0.45)";
    ctx.setLineDash([6, 6]);
    ctx.lineWidth = 1;
    ctx.stroke();
    ctx.setLineDash([]);

    for (var r = 0; r < htQuarterSchyotyController.ROWS; r++) {
        htQuarterSchyotyDrawRow(r, ctx);
    }
    htQuarterSchyotyDrawKeyboardFocus(ctx);
}

function htQuarterSchyotyDrawRow(r, ctx) {
    var y = htQuarterSchyotyController.rowY[r];
    var radius = htQuarterSchyotyController.beadR;

    {
        ctx.beginPath();
        ctx.moveTo(htQuarterSchyotyController.wireL, y);
        ctx.lineTo(htQuarterSchyotyController.wireR, y);
        ctx.strokeStyle = r === 3 ? "#4f7a3a" : (r < 3 ? "#3f6f8f" : "#b08054");
        ctx.lineWidth = r < 4 ? 3 : 2;
        ctx.stroke();
        ctx.strokeStyle = "#e9c48b";
        ctx.lineWidth = 1;
        ctx.stroke();
    }

    var beadCount = htQuarterSchyotyController.BEADS[r];
    var count = htQuarterSchyotyController.state[r];

    for (var p = 0; p < count; p++) {
        var activeX = htQuarterSchyotyController.activeX0 +
                      p * htQuarterSchyotyController.beadStep;
        htQuarterSchyotyDrawBead(ctx, activeX, y, true, p, r);
    }
    for (var q = 0; q < beadCount - count; q++) {
        var inactiveX = htQuarterSchyotyController.inactiveX0 -
                        q * htQuarterSchyotyController.beadStep;
        htQuarterSchyotyDrawBead(ctx, inactiveX, y, false, beadCount - q - 1, r);
    }

    ctx.fillStyle = r < 4 ? "#244d63" : "#3a2a1a";
    ctx.font = "bold 10px sans-serif";
    ctx.textAlign = "center";
    ctx.textBaseline = "bottom";
    ctx.fillText(htQuarterSchyotyText(htQuarterSchyotyController.LABELS[r]),
                 htQuarterSchyotyController.W / 2, y - radius - 4);

    ctx.fillStyle = "#3a2a1a";
    ctx.font = "bold 10px monospace";
    ctx.textAlign = "left";
    ctx.textBaseline = "top";
    ctx.fillText(count + "/" + beadCount,
                 htQuarterSchyotyController.wireL + 3, y + radius + 4);
}

function htQuarterSchyotyDrawBead(ctx, x, y, active, idx, row) {
    var radius = htQuarterSchyotyController.beadR;
    var isWhole = row >= 4;
    var isQuarter = row === 3;
    var isFiveBead = isWhole && (idx === 4 || idx === 5);

    ctx.shadowBlur = active ? 3 : 1;
    ctx.shadowColor = "rgba(0,0,0,0.25)";

    var grad = ctx.createRadialGradient(
        x - radius * 0.3, y - radius * 0.3, radius * 0.1, x, y, radius
    );
    if (isQuarter) {
        grad.addColorStop(0, active ? "#9ed886" : "#7fa46f");
        grad.addColorStop(1, active ? "#4f8a3e" : "#496c3d");
    } else if (!isWhole) {
        grad.addColorStop(0, active ? "#9dcdea" : "#85a8bd");
        grad.addColorStop(1, active ? "#3f7fa6" : "#476c82");
    } else if (isFiveBead) {
        grad.addColorStop(0, active ? "#d0d0d0" : "#a0a0a0");
        grad.addColorStop(1, active ? "#808080" : "#606060");
    } else if (active) {
        grad.addColorStop(0, "#f5c860");
        grad.addColorStop(1, "#b08030");
    } else {
        grad.addColorStop(0, "#d4bc98");
        grad.addColorStop(1, "#8a7050");
    }

    ctx.beginPath();
    ctx.arc(x, y, radius, 0, Math.PI * 2);
    ctx.fillStyle = grad;
    ctx.fill();
    ctx.shadowBlur = 0;
    ctx.strokeStyle = active ? "#6a4a1a" : "#5a4030";
    ctx.lineWidth = active ? 1.5 : 1;
    ctx.stroke();

    ctx.beginPath();
    ctx.arc(x - radius * 0.25, y - radius * 0.25, radius * 0.25, 0, Math.PI * 2);
    ctx.fillStyle = active ? "rgba(255,235,190,0.6)" : "rgba(240,225,205,0.35)";
    ctx.fill();
}

function htQuarterSchyotyHitTest(mx, my) {
    var radius = htQuarterSchyotyController.beadR;
    var row = -1;
    var nearest = Infinity;
    for (var i = 0; i < htQuarterSchyotyController.ROWS; i++) {
        var distance = Math.abs(my - htQuarterSchyotyController.rowY[i]);
        if (distance < nearest) {
            nearest = distance;
            row = i;
        }
    }
    if (row < 0) return null;
    var tolerance = Math.min(radius + 6, htQuarterSchyotyController.rowSp * 0.45);
    if (nearest > tolerance) return null;

    var beadCount = htQuarterSchyotyController.BEADS[row];
    var count = htQuarterSchyotyController.state[row];

    for (var p = 0; p < count; p++) {
        var activeX = htQuarterSchyotyController.activeX0 +
                      p * htQuarterSchyotyController.beadStep;
        if (Math.abs(mx - activeX) < radius + 5) {
            return { row: row, pos: p, side: "active" };
        }
    }
    for (var q = 0; q < beadCount - count; q++) {
        var inactiveX = htQuarterSchyotyController.inactiveX0 -
                        q * htQuarterSchyotyController.beadStep;
        if (Math.abs(mx - inactiveX) < radius + 5) {
            return { row: row, pos: q, side: "inactive" };
        }
    }
    return null;
}

function htQuarterSchyotyToggle(hit) {
    var beadCount = htQuarterSchyotyController.BEADS[hit.row];
    if (hit.side === "active") {
        htQuarterSchyotyController.state[hit.row] = hit.pos;
    } else {
        htQuarterSchyotyController.state[hit.row] = beadCount - hit.pos;
    }
    htQuarterSchyotyController.totalThousandths =
        htQuarterSchyotyTotalThousandths();
    htQuarterSchyotyRender();
    htQuarterSchyotyUpdateDisplay();
}

// Keyboard focus: the canvas itself is focusable, and the arrow keys move a
// row/bead cursor so the board can be operated without a pointer. The cursor
// reuses htQuarterSchyotyToggle, so keyboard changes go through the same state,
// total and display-update flow as pointer clicks.
function htQuarterSchyotyFocusedBeadX() {
    var ctl = htQuarterSchyotyController;
    var row = ctl.focusedRow;
    var pos = ctl.focusedPos;
    if (pos < ctl.state[row]) {
        return ctl.activeX0 + pos * ctl.beadStep;
    }
    var inactivePos = ctl.BEADS[row] - 1 - pos;
    return ctl.inactiveX0 - inactivePos * ctl.beadStep;
}

function htQuarterSchyotyDrawKeyboardFocus(ctx) {
    var ctl = htQuarterSchyotyController;
    if (!ctl.keyboardFocused) return;
    var row = ctl.focusedRow;
    if (row < 0 || row >= ctl.ROWS) return;
    var y = ctl.rowY[row];
    var half = ctl.rowSp * 0.45;
    ctx.save();
    ctx.fillStyle = "rgba(247, 179, 43, 0.16)";
    ctx.strokeStyle = "#f7b32b";
    ctx.lineWidth = 2;
    ctx.beginPath();
    if (typeof ctx.roundRect === "function") {
        ctx.roundRect(ctl.wireL - 6, y - half, ctl.wireR - ctl.wireL + 12, half * 2, 8);
    } else {
        ctx.rect(ctl.wireL - 6, y - half, ctl.wireR - ctl.wireL + 12, half * 2);
    }
    ctx.fill();
    ctx.stroke();
    ctx.beginPath();
    ctx.arc(htQuarterSchyotyFocusedBeadX(), y, ctl.beadR + 4, 0, Math.PI * 2);
    ctx.strokeStyle = "#1f2a0e";
    ctx.lineWidth = 2;
    ctx.setLineDash([4, 3]);
    ctx.stroke();
    ctx.restore();
}

function htQuarterSchyotyToggleFocusedBead() {
    var ctl = htQuarterSchyotyController;
    var row = ctl.focusedRow;
    var pos = ctl.focusedPos;
    if (pos < ctl.state[row]) {
        htQuarterSchyotyToggle({ row: row, pos: pos, side: "active" });
    } else {
        htQuarterSchyotyToggle({
            row: row,
            pos: ctl.BEADS[row] - 1 - pos,
            side: "inactive"
        });
    }
}

function htQuarterSchyotyHandleKeydown(event) {
    var ctl = htQuarterSchyotyController;
    if (event.key === "ArrowUp") {
        ctl.focusedRow = Math.min(ctl.ROWS - 1, ctl.focusedRow + 1);
        ctl.focusedPos = Math.min(ctl.focusedPos, ctl.BEADS[ctl.focusedRow] - 1);
    } else if (event.key === "ArrowDown") {
        ctl.focusedRow = Math.max(0, ctl.focusedRow - 1);
        ctl.focusedPos = Math.min(ctl.focusedPos, ctl.BEADS[ctl.focusedRow] - 1);
    } else if (event.key === "ArrowLeft") {
        ctl.focusedPos = Math.max(0, ctl.focusedPos - 1);
    } else if (event.key === "ArrowRight") {
        ctl.focusedPos = Math.min(ctl.BEADS[ctl.focusedRow] - 1, ctl.focusedPos + 1);
    } else if (event.key === "Enter" || event.key === " " || event.key === "Spacebar") {
        htQuarterSchyotyToggleFocusedBead();
        event.preventDefault();
        return;
    } else {
        return;
    }
    event.preventDefault();
    htQuarterSchyotyRender();
}

function htQuarterSchyotyHandleFocus() {
    htQuarterSchyotyController.keyboardFocused = true;
    htQuarterSchyotyRender();
}

function htQuarterSchyotyHandleBlur() {
    htQuarterSchyotyController.keyboardFocused = false;
    htQuarterSchyotyRender();
}

function htQuarterSchyotyReset() {
    for (var r = 0; r < htQuarterSchyotyController.ROWS; r++) {
        htQuarterSchyotyController.state[r] = 0;
    }
    htQuarterSchyotyController.totalThousandths = 0;
    var fb = document.getElementById("feedbackArea");
    if (fb) fb.innerHTML = "";
    var sv = document.getElementById("schyotySuccess");
    if (sv) {
        sv.style.display = "none";
        sv.style.visibility = "hidden";
    }
    htQuarterSchyotyFillGame();
    htQuarterSchyotyRender();
    htQuarterSchyotyUpdateDisplay();
}

function htQuarterSchyotyFillGame() {
    var cmp = document.getElementById("schyotyCMP");
    if (!cmp) return;

    var sv = document.getElementById("schyotySuccess");
    if (sv) {
        sv.style.display = "none";
        sv.style.visibility = "hidden";
    }

    var level = htQuarterSchyotyController.gameLevel || 0;
    htQuarterSchyotyController.currentTargetLevel = level;
    var target;

    switch (level) {
        case 0:
            target = (1 + Math.floor(Math.random() * 3)) * 250;
            break;
        case 1:
            target = (1 + Math.floor(Math.random() * 9)) * 100;
            break;
        case 2:
            target = (1 + Math.floor(Math.random() * 99)) * 10;
            break;
        case 3:
            target = 1 + Math.floor(Math.random() * 999);
            break;
        default:
            target = (1 + Math.floor(Math.random() * 9)) * 1000 +
                     (Math.floor(Math.random() * 4) * 250) +
                     Math.floor(Math.random() * 1000);
            break;
    }

    htQuarterSchyotyController.gameLevel =
        (level + 1) % htQuarterSchyotyController.LEVELS;
    htQuarterSchyotyController.currentTargetText =
        htQuarterSchyotyFormatThousandths(target);
    cmp.innerText = htQuarterSchyotyController.currentTargetText;
}

function htQuarterSchyotyHandleClick(event) {
    var cvs = htQuarterSchyotyController.canvas;
    if (!cvs) return;
    var rect = cvs.getBoundingClientRect();
    var sx = cvs.width / rect.width;
    var sy = cvs.height / rect.height;
    var cx;
    var cy;
    if (event.touches) {
        cx = event.touches[0].clientX;
        cy = event.touches[0].clientY;
        event.preventDefault();
    } else {
        cx = event.clientX;
        cy = event.clientY;
    }
    var hit = htQuarterSchyotyHitTest(
        (cx - rect.left) * sx, (cy - rect.top) * sy
    );
    if (hit) {
        // Move the visible focus cursor to the row/bead that was clicked, so
        // the highlight follows the pointer instead of staying on the row
        // that was last selected with the keyboard.
        htQuarterSchyotyController.focusedRow = hit.row;
        htQuarterSchyotyController.focusedPos =
            hit.side === "active" ? hit.pos :
            htQuarterSchyotyController.BEADS[hit.row] - 1 - hit.pos;
        htQuarterSchyotyToggle(hit);
    }
}

function htQuarterSchyotyBindEvents() {
    var cvs = htQuarterSchyotyController.canvas;
    if (!cvs) return;
    cvs.addEventListener("click", htQuarterSchyotyHandleClick);
    cvs.addEventListener("touchstart", htQuarterSchyotyHandleClick, { passive: false });
    cvs.addEventListener("keydown", htQuarterSchyotyHandleKeydown);
    cvs.addEventListener("focus", htQuarterSchyotyHandleFocus);
    cvs.addEventListener("blur", htQuarterSchyotyHandleBlur);
    if (!cvs.hasAttribute("tabindex")) cvs.setAttribute("tabindex", "0");
    if (!cvs.hasAttribute("role")) cvs.setAttribute("role", "application");
    if (!cvs.hasAttribute("aria-label")) {
        cvs.setAttribute("aria-label", "Interactive schyoty abacus with thousandths, hundredths, tenths, quarter, units and higher whole-number wires. Use the Up and Down arrow keys to choose a row, the Left and Right arrow keys to choose a bead, and Enter or Space to move the selected bead to the other side.");
    }

    var resetButton = document.getElementById("schyotyResetBtn");
    if (resetButton) {
        resetButton.addEventListener("click", htQuarterSchyotyReset);
    }

    window.addEventListener("resize", function () {
        htQuarterSchyotyComputeLayout();
        htQuarterSchyotyRender();
    });
}

function htQuarterSchyotyInit() {
    htQuarterSchyotyController.gameLevel = 0;
    htQuarterSchyotyController.canvas = document.getElementById("schyotyCanvas");
    if (!htQuarterSchyotyController.canvas) return;
    htQuarterSchyotyController.ctx =
        htQuarterSchyotyController.canvas.getContext("2d");
    if (!htQuarterSchyotyController.ctx) return;

    htQuarterSchyotyController.focusedRow = 0;
    htQuarterSchyotyController.focusedPos = 0;
    htQuarterSchyotyController.keyboardFocused = false;
    htQuarterSchyotyInitState();
    htQuarterSchyotyComputeLayout();
    htQuarterSchyotyBindEvents();
    htQuarterSchyotyFillGame();
    htQuarterSchyotyController.totalThousandths =
        htQuarterSchyotyTotalThousandths();
    htQuarterSchyotyRender();
    htQuarterSchyotyUpdateDisplay();
}

function htQuarterSchyotyLoadContent() {
    if (document.readyState === "loading") {
        document.addEventListener("DOMContentLoaded", htQuarterSchyotyInit);
    } else {
        htQuarterSchyotyInit();
    }
}

function htLoadContent() {
    htWriteNavigation();
    htSetImageSrc("imgQuarterAbacus", "images/BritishMuseum/289044001.jpg");
    htQuarterSchyotyLoadContent();
    return false;
}
