// SPDX-License-Identifier: GPL-3.0-or-later

//
// Chosen-number Schyoty (счёты) practice board.
//
// The board is the one used by the quarter/decimal Schyoty practice: rows are
// stored from the bottom up as thousandths, hundredths, tenths, quarters,
// units, tens and the remaining whole-number orders. Unlike that practice,
// the target is not drawn at random. The user first enters any number from
// 0.001 to 999999999 (with up to three decimal places), and only then is the
// Schyoty revealed for the exercise.
//

var htChosenSchyotyController = {};

htChosenSchyotyController.ROWS = 13;
htChosenSchyotyController.BEADS = [10, 10, 10, 4, 10, 10, 10, 10, 10, 10, 10, 10, 10];
htChosenSchyotyController.LABELS = [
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

htChosenSchyotyController.MIN_THOUSANDTHS = 1;
htChosenSchyotyController.MAX_THOUSANDTHS = 999999999 * 1000;
htChosenSchyotyController.MIN_TEXT = "0.001";
htChosenSchyotyController.MAX_TEXT = "999999999";

function htChosenSchyotyText(id) {
    var element = document.getElementById(id);
    if (!element) return "";
    return element.textContent || element.innerText || "";
}

function htChosenSchyotyFormat(template, data) {
    var result = String(template === undefined || template === null ? "" : template);
    Object.keys(data || {}).forEach(function (key) {
        result = result.split("{" + key + "}").join(String(data[key]));
    });
    return result;
}

function htChosenSchyotyFormatThousandths(value) {
    var sign = value < 0 ? "-" : "";
    var abs = Math.abs(value);
    var whole = Math.floor(abs / 1000);
    var frac = String(abs % 1000).padStart(3, "0").replace(/0+$/, "");
    return sign + String(whole) + (frac ? "." + frac : "");
}

function htChosenSchyotyInitState() {
    htChosenSchyotyController.state = [];
    for (var r = 0; r < htChosenSchyotyController.ROWS; r++) {
        htChosenSchyotyController.state.push(0);
    }
    htChosenSchyotyController.totalThousandths = 0;
}

function htChosenSchyotyComputeLayout() {
    var cvs = htChosenSchyotyController.canvas;
    if (!cvs) return;
    htChosenSchyotyController.W = cvs.width;
    htChosenSchyotyController.H = cvs.height;

    var topMargin = 24;
    var bottomMargin = 30;
    var labelGap = 4;
    var labelHeight = 12;
    var wireL = 14;
    var wireR = htChosenSchyotyController.W - wireL;
    htChosenSchyotyController.wireL = wireL;
    htChosenSchyotyController.wireR = wireR;

    var beadSpace = (wireR - wireL) / 11;
    var rowSp = (htChosenSchyotyController.H - topMargin - bottomMargin) /
                (htChosenSchyotyController.ROWS - 1);
    var radius = Math.min(beadSpace * 0.4, rowSp * 0.4, 18);
    radius = Math.max(radius, 8);

    // The label of the highest row is drawn above its wire, so the top margin
    // must also fit the bead radius, the label gap and the label height.
    var minTopMargin = radius + labelGap + labelHeight + 2;
    if (topMargin < minTopMargin) {
        topMargin = minTopMargin;
        rowSp = (htChosenSchyotyController.H - topMargin - bottomMargin) /
                (htChosenSchyotyController.ROWS - 1);
        radius = Math.min(beadSpace * 0.4, rowSp * 0.4, 18);
        radius = Math.max(radius, 8);
    }

    htChosenSchyotyController.rowSp = rowSp;
    htChosenSchyotyController.rowY = [];
    for (var r = 0; r < htChosenSchyotyController.ROWS; r++) {
        htChosenSchyotyController.rowY.push(
            htChosenSchyotyController.H - bottomMargin - r * rowSp
        );
    }

    htChosenSchyotyController.beadR = radius;
    htChosenSchyotyController.beadStep = radius * 2;

    htChosenSchyotyController.activeX0 = wireL + radius + 2;
    htChosenSchyotyController.inactiveX0 = wireR - radius - 2;
}

function htChosenSchyotyTotalThousandths() {
    var total = 0;
    for (var r = 4; r < htChosenSchyotyController.ROWS; r++) {
        total += htChosenSchyotyController.state[r] *
                 Math.pow(10, r - 4) * 1000;
    }
    total += htChosenSchyotyController.state[3] * 250;
    total += htChosenSchyotyController.state[2] * 100;
    total += htChosenSchyotyController.state[1] * 10;
    total += htChosenSchyotyController.state[0];
    return total;
}

function htChosenSchyotyHideSuccess() {
    var sv = document.getElementById("schyotySuccess");
    if (sv) {
        sv.style.display = "none";
        sv.style.visibility = "hidden";
    }
    var fb = document.getElementById("feedbackArea");
    if (fb) fb.innerHTML = "";
}

function htChosenSchyotyUpdateDisplay() {
    var ctl = htChosenSchyotyController;
    var value = htChosenSchyotyFormatThousandths(ctl.totalThousandths);
    var valueSpan = document.getElementById("schyotyValue");
    if (valueSpan) valueSpan.innerText = value;

    var correct = ctl.targetThousandths !== null &&
                  ctl.totalThousandths === ctl.targetThousandths;
    var sv = document.getElementById("schyotySuccess");
    var fb = document.getElementById("feedbackArea");

    if (correct) {
        if (sv) {
            sv.style.display = "inline";
            sv.style.visibility = "visible";
        }
        if (fb) {
            var msg = document.getElementById("txt_chosenSchyotyCongrats");
            if (msg) {
                var number = ctl.currentTargetText;
                var box = document.createElement("div");
                box.className = "congrats";
                box.textContent = htChosenSchyotyFormat(
                    htChosenSchyotyText("txt_chosenSchyotyCongrats"),
                    { "number": number }
                );
                fb.textContent = "";
                fb.appendChild(box);
            }
        }
    } else {
        htChosenSchyotyHideSuccess();
    }
}

function htChosenSchyotyUpdateStatus() {
    var status = document.getElementById("schyotyBoardStatus");
    if (!status) return;
    var ctl = htChosenSchyotyController;
    var row = ctl.focusedRow;
    if (row < 0 || row >= ctl.ROWS) return;
    status.textContent = htChosenSchyotyFormat(
        htChosenSchyotyText("txt_chosenSchyotyStatus"), {
            "row": htChosenSchyotyText(ctl.LABELS[row]),
            "bead": ctl.focusedPos + 1,
            "total": ctl.BEADS[row],
            "active": ctl.state[row]
        });
}

function htChosenSchyotyRender() {
    var ctx = htChosenSchyotyController.ctx;
    if (!ctx) return;
    var W = htChosenSchyotyController.W;
    var H = htChosenSchyotyController.H;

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

    var dividerY = (htChosenSchyotyController.rowY[3] +
                    htChosenSchyotyController.rowY[4]) / 2;
    ctx.beginPath();
    ctx.moveTo(htChosenSchyotyController.wireL, dividerY);
    ctx.lineTo(htChosenSchyotyController.wireR, dividerY);
    ctx.strokeStyle = "rgba(138, 107, 63, 0.45)";
    ctx.setLineDash([6, 6]);
    ctx.lineWidth = 1;
    ctx.stroke();
    ctx.setLineDash([]);

    for (var r = 0; r < htChosenSchyotyController.ROWS; r++) {
        htChosenSchyotyDrawRow(r, ctx);
    }
    htChosenSchyotyDrawKeyboardFocus(ctx);
    htChosenSchyotyUpdateStatus();
}

function htChosenSchyotyDrawRow(r, ctx) {
    var y = htChosenSchyotyController.rowY[r];
    var radius = htChosenSchyotyController.beadR;

    ctx.beginPath();
    ctx.moveTo(htChosenSchyotyController.wireL, y);
    ctx.lineTo(htChosenSchyotyController.wireR, y);
    ctx.strokeStyle = r === 3 ? "#4f7a3a" : (r < 3 ? "#3f6f8f" : "#b08054");
    ctx.lineWidth = r < 4 ? 3 : 2;
    ctx.stroke();
    ctx.strokeStyle = "#e9c48b";
    ctx.lineWidth = 1;
    ctx.stroke();

    var beadCount = htChosenSchyotyController.BEADS[r];
    var count = htChosenSchyotyController.state[r];

    for (var p = 0; p < count; p++) {
        var activeX = htChosenSchyotyController.activeX0 +
                      p * htChosenSchyotyController.beadStep;
        htChosenSchyotyDrawBead(ctx, activeX, y, true, p, r);
    }
    for (var q = 0; q < beadCount - count; q++) {
        var inactiveX = htChosenSchyotyController.inactiveX0 -
                        q * htChosenSchyotyController.beadStep;
        htChosenSchyotyDrawBead(ctx, inactiveX, y, false, beadCount - q - 1, r);
    }

    ctx.fillStyle = r < 4 ? "#244d63" : "#3a2a1a";
    ctx.font = "bold 10px sans-serif";
    ctx.textAlign = "center";
    ctx.textBaseline = "bottom";
    ctx.fillText(htChosenSchyotyText(htChosenSchyotyController.LABELS[r]),
                 htChosenSchyotyController.W / 2, y - radius - 4);

    ctx.fillStyle = "#3a2a1a";
    ctx.font = "bold 10px monospace";
    ctx.textAlign = "left";
    ctx.textBaseline = "top";
    ctx.fillText(count + "/" + beadCount,
                 htChosenSchyotyController.wireL + 3, y + radius + 4);
}

function htChosenSchyotyDrawBead(ctx, x, y, active, idx, row) {
    var radius = htChosenSchyotyController.beadR;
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

function htChosenSchyotyHitTest(mx, my) {
    var radius = htChosenSchyotyController.beadR;
    var row = -1;
    var nearest = Infinity;
    for (var i = 0; i < htChosenSchyotyController.ROWS; i++) {
        var distance = Math.abs(my - htChosenSchyotyController.rowY[i]);
        if (distance < nearest) {
            nearest = distance;
            row = i;
        }
    }
    if (row < 0) return null;
    var tolerance = Math.min(radius + 6, htChosenSchyotyController.rowSp * 0.45);
    if (nearest > tolerance) return null;

    var beadCount = htChosenSchyotyController.BEADS[row];
    var count = htChosenSchyotyController.state[row];

    for (var p = 0; p < count; p++) {
        var activeX = htChosenSchyotyController.activeX0 +
                      p * htChosenSchyotyController.beadStep;
        if (Math.abs(mx - activeX) < radius + 5) {
            return { row: row, pos: p, side: "active" };
        }
    }
    for (var q = 0; q < beadCount - count; q++) {
        var inactiveX = htChosenSchyotyController.inactiveX0 -
                        q * htChosenSchyotyController.beadStep;
        if (Math.abs(mx - inactiveX) < radius + 5) {
            return { row: row, pos: q, side: "inactive" };
        }
    }
    return null;
}

function htChosenSchyotyToggle(hit) {
    var beadCount = htChosenSchyotyController.BEADS[hit.row];
    if (hit.side === "active") {
        htChosenSchyotyController.state[hit.row] = hit.pos;
    } else {
        htChosenSchyotyController.state[hit.row] = beadCount - hit.pos;
    }
    htChosenSchyotyController.totalThousandths =
        htChosenSchyotyTotalThousandths();
    htChosenSchyotyRender();
    htChosenSchyotyUpdateDisplay();
}

function htChosenSchyotyFocusedBeadX() {
    var ctl = htChosenSchyotyController;
    var row = ctl.focusedRow;
    var pos = ctl.focusedPos;
    if (pos < ctl.state[row]) {
        return ctl.activeX0 + pos * ctl.beadStep;
    }
    var inactivePos = ctl.BEADS[row] - 1 - pos;
    return ctl.inactiveX0 - inactivePos * ctl.beadStep;
}

function htChosenSchyotyDrawKeyboardFocus(ctx) {
    var ctl = htChosenSchyotyController;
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
    ctx.arc(htChosenSchyotyFocusedBeadX(), y, ctl.beadR + 4, 0, Math.PI * 2);
    ctx.strokeStyle = "#1f2a0e";
    ctx.lineWidth = 2;
    ctx.setLineDash([4, 3]);
    ctx.stroke();
    ctx.restore();
}

function htChosenSchyotyToggleFocusedBead() {
    var ctl = htChosenSchyotyController;
    var row = ctl.focusedRow;
    var pos = ctl.focusedPos;
    if (pos < ctl.state[row]) {
        htChosenSchyotyToggle({ row: row, pos: pos, side: "active" });
    } else {
        htChosenSchyotyToggle({
            row: row,
            pos: ctl.BEADS[row] - 1 - pos,
            side: "inactive"
        });
    }
}

function htChosenSchyotyHandleKeydown(event) {
    var ctl = htChosenSchyotyController;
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
        htChosenSchyotyToggleFocusedBead();
        event.preventDefault();
        return;
    } else {
        return;
    }
    event.preventDefault();
    htChosenSchyotyRender();
}

function htChosenSchyotyHandleFocus() {
    htChosenSchyotyController.keyboardFocused = true;
    htChosenSchyotyRender();
}

function htChosenSchyotyHandleBlur() {
    htChosenSchyotyController.keyboardFocused = false;
    htChosenSchyotyRender();
}

function htChosenSchyotyShowSetup() {
    var setup = document.getElementById("schyotyChooserSetup");
    var game = document.getElementById("schyotyChooserGame");
    if (setup) setup.classList.remove("htChooserHidden");
    if (game) game.classList.add("htChooserHidden");
}

function htChosenSchyotyShowGame() {
    var setup = document.getElementById("schyotyChooserSetup");
    var game = document.getElementById("schyotyChooserGame");
    if (setup) setup.classList.add("htChooserHidden");
    if (game) game.classList.remove("htChooserHidden");
    // The canvas uses its width attribute for layout, but recomputing keeps
    // the mouse hit regions accurate after the container becomes visible.
    htChosenSchyotyComputeLayout();
    htChosenSchyotyRender();
}

function htChosenSchyotyShowError(errorId) {
    var el = document.getElementById("schyotyChooseError");
    if (!el) return;
    el.textContent = htChosenSchyotyFormat(htChosenSchyotyText(errorId), {
        "min": htChosenSchyotyController.MIN_TEXT,
        "max": htChosenSchyotyController.MAX_TEXT
    });
}

// Parse the user's decimal text without relying on floating-point arithmetic.
// The board counts thousandths, so the number is stored as an integer count of
// thousandths (999999999.999 is still well below Number.MAX_SAFE_INTEGER).
function htChosenSchyotyParseNumber(raw) {
    var text = String(raw === undefined || raw === null ? "" : raw).trim();
    if (!/^\d+(?:\.\d+)?$/.test(text)) {
        return { "error": "txt_chosenSchyotyInvalidFormat" };
    }
    var parts = text.split(".");
    var intStr = parts[0].replace(/^0+(?=\d)/, "");
    if (intStr === "") intStr = "0";
    var frac = parts.length > 1 ? parts[1] : "";
    while (frac.length > 0 && frac.charAt(frac.length - 1) === "0") {
        frac = frac.slice(0, -1);
    }
    if (frac.length > 3) {
        return { "error": "txt_chosenSchyotyInvalidDecimals" };
    }
    while (frac.length < 3) frac += "0";
    var thousandths = Number(intStr) * 1000 + Number(frac === "" ? "0" : frac);
    if (thousandths < htChosenSchyotyController.MIN_THOUSANDTHS ||
        thousandths > htChosenSchyotyController.MAX_THOUSANDTHS) {
        return { "error": "txt_chosenSchyotyInvalidRange" };
    }
    return {
        "thousandths": thousandths,
        "text": htChosenSchyotyFormatThousandths(thousandths)
    };
}

function htChosenSchyotyReadNumber() {
    var input = document.getElementById("chosenSchyotyInput");
    var parsed = htChosenSchyotyParseNumber(input ? input.value : "");
    var error = document.getElementById("schyotyChooseError");
    if (parsed.error) {
        htChosenSchyotyShowError(parsed.error);
        return null;
    }
    if (error) error.innerHTML = "";
    return parsed;
}

function htChosenSchyotyClearBoard() {
    htChosenSchyotyInitState();
    htChosenSchyotyHideSuccess();
    htChosenSchyotyRender();
    htChosenSchyotyUpdateDisplay();
}

function htChosenSchyotySetTarget(parsed) {
    var ctl = htChosenSchyotyController;
    ctl.targetThousandths = parsed.thousandths;
    ctl.currentTargetText = parsed.text;
    var cmp = document.getElementById("schyotyCMP");
    if (cmp) cmp.innerText = parsed.text;
}

function htChosenSchyotyStartChallenge() {
    var parsed = htChosenSchyotyReadNumber();
    if (!parsed) return;
    htChosenSchyotyShowGame();
    htChosenSchyotySetTarget(parsed);
    htChosenSchyotyClearBoard();
    var input = document.getElementById("chosenSchyotyInput");
    if (input) input.blur();
}

function htChosenSchyotyReset() {
    if (htChosenSchyotyController.targetThousandths === null) return;
    htChosenSchyotyClearBoard();
}

function htChosenSchyotyNewNumber() {
    var ctl = htChosenSchyotyController;
    ctl.targetThousandths = null;
    ctl.currentTargetText = "";
    ctl.keyboardFocused = false;
    ctl.focusedRow = 0;
    ctl.focusedPos = 0;
    var input = document.getElementById("chosenSchyotyInput");
    if (input) input.value = "";
    var error = document.getElementById("schyotyChooseError");
    if (error) error.innerHTML = "";
    var cmp = document.getElementById("schyotyCMP");
    if (cmp) cmp.innerText = "";
    htChosenSchyotyClearBoard();
    htChosenSchyotyShowSetup();
    if (input) input.focus();
}

function htChosenSchyotyHandleClick(event) {
    var cvs = htChosenSchyotyController.canvas;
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
    var hit = htChosenSchyotyHitTest(
        (cx - rect.left) * sx, (cy - rect.top) * sy
    );
    if (hit) {
        // Move the visible focus cursor to the row/bead that was clicked, so
        // the highlight follows the pointer instead of staying on the row
        // that was last selected with the keyboard.
        htChosenSchyotyController.focusedRow = hit.row;
        htChosenSchyotyController.focusedPos =
            hit.side === "active" ? hit.pos :
            htChosenSchyotyController.BEADS[hit.row] - 1 - hit.pos;
        htChosenSchyotyToggle(hit);
    }
}

function htChosenSchyotyBindEvents() {
    var cvs = htChosenSchyotyController.canvas;
    if (!cvs) return;
    cvs.addEventListener("click", htChosenSchyotyHandleClick);
    cvs.addEventListener("touchstart", htChosenSchyotyHandleClick, { passive: false });
    cvs.addEventListener("keydown", htChosenSchyotyHandleKeydown);
    cvs.addEventListener("focus", htChosenSchyotyHandleFocus);
    cvs.addEventListener("blur", htChosenSchyotyHandleBlur);
    if (!cvs.hasAttribute("tabindex")) cvs.setAttribute("tabindex", "0");
    if (!cvs.hasAttribute("role")) cvs.setAttribute("role", "application");

    var representBtn = document.getElementById("schyotyRepresentBtn");
    if (representBtn) {
        representBtn.addEventListener("click", htChosenSchyotyStartChallenge);
    }
    var resetBtn = document.getElementById("schyotyResetBtn");
    if (resetBtn) {
        resetBtn.addEventListener("click", htChosenSchyotyReset);
    }
    var newNumberBtn = document.getElementById("schyotyNewNumberBtn");
    if (newNumberBtn) {
        newNumberBtn.addEventListener("click", htChosenSchyotyNewNumber);
    }
    var input = document.getElementById("chosenSchyotyInput");
    if (input) {
        input.addEventListener("keydown", function (event) {
            if (event.key === "Enter") {
                event.preventDefault();
                htChosenSchyotyStartChallenge();
            }
        });
    }

    window.addEventListener("resize", function () {
        htChosenSchyotyComputeLayout();
        htChosenSchyotyRender();
    });
}

function htChosenSchyotyInit() {
    var ctl = htChosenSchyotyController;
    ctl.targetThousandths = null;
    ctl.currentTargetText = "";
    ctl.canvas = document.getElementById("schyotyCanvas");
    if (!ctl.canvas) return;
    ctl.ctx = ctl.canvas.getContext("2d");
    if (!ctl.ctx) return;

    ctl.focusedRow = 0;
    ctl.focusedPos = 0;
    ctl.keyboardFocused = false;
    htChosenSchyotyInitState();
    htChosenSchyotyComputeLayout();
    htChosenSchyotyBindEvents();
    htChosenSchyotyRender();
    htChosenSchyotyUpdateDisplay();
    htChosenSchyotyShowSetup();
}

function htChosenSchyotyLoadContent() {
    if (document.readyState === "loading") {
        document.addEventListener("DOMContentLoaded", htChosenSchyotyInit);
    } else {
        htChosenSchyotyInit();
    }
}

function htLoadContent() {
    htWriteNavigation();
    htChosenSchyotyLoadContent();
    return false;
}
