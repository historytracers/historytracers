// SPDX-License-Identifier: GPL-3.0-or-later


// ===================== ABACUS CORE =====================
var localSorobanController = {
    "abacusMode": "suanpan",
    "COLUMNS": 9,
    "state": [],
    "decimalMarkerCol": 8,
    "canvas": null,
    "ctx": null,
    "canvasWidth": 860,
    "canvasHeight": 400,
    "colWidth": 0,
    "margin": { top: 48, bottom: 48 },
    "startX": 0,
    "ballRadius": 0,
    "upperPositions": [],
    "lowerPositions": [],
    "upperBeadCount": 2,
    "lowerBeadCount": 5,
    "decimalTrackY": 0,
    "decimalTrackTop": 0,
    "decimalTrackBottom": 0,
    "barY": 0,
    "isDraggingDecimal": false,
    "verticalStep": 22,
    "currentLevel": "units",
    "currentExercise": { a:0, b:0, expected:0 },
    "steps": [],
    "currentStepIdx": 0,
    "stepCompleted": false,
    "finalCongratsShown": false,
    "exerciseStarted": false,
    "TextManager": null,
    "schyotyState": [],
    "schyotyRowY": [],
    "schyotyBeadR": 0,
    "schyotyBeadStep": 0,
    "schyotyActiveX0": 0,
    "schyotyInactiveX0": 0,
    "schyotyWireL": 14,
    "calculiState": []
};

function htSorobanGetBeadConfig() {
    if (localSorobanController.abacusMode === "soroban") return { upperMax: 1, lowerMax: 4 };
    else return { upperMax: 2, lowerMax: 5 };
}

function htSorobanInitState() {
    const { upperMax, lowerMax } = htSorobanGetBeadConfig();
    localSorobanController.state = [];
    for(let i=0; i<localSorobanController.COLUMNS; i++){
        localSorobanController.state.push({ upper: 0, lower: 0, upperMax: upperMax, lowerMax: lowerMax });
    }
}

function htSorobanGetCurrentNumericValue() {
    if (localSorobanController.abacusMode === 'schyoty') {
        return htSchyotyGetNumericValue();
    }
    if (localSorobanController.abacusMode === 'calculi') {
        return htCalculiGetNumericValue();
    }
    let digits = [];
    for(let i=0; i<localSorobanController.COLUMNS; i++){
        let col = localSorobanController.state[i];
        let colVal = (col.upper * 5) + col.lower;
        if (colVal > 9) colVal = 9;
        digits.push(colVal);
    }
    const markerPos = localSorobanController.decimalMarkerCol;
    let intValue = 0;
    for(let i=0; i<=markerPos; i++) intValue = intValue * 10 + digits[i];
    return intValue;
}

function htSorobanSetToNumber(value) {
    if (localSorobanController.abacusMode === 'schyoty') {
        htSchyotySetToNumber(value);
        return;
    }
    if (localSorobanController.abacusMode === 'calculi') {
        htCalculiSetToNumber(value);
        return;
    }
    if (isNaN(value)) value = 0;
    for(let i=0; i<localSorobanController.COLUMNS; i++){
        localSorobanController.state[i].upper = 0;
        localSorobanController.state[i].lower = 0;
    }
    let str = Math.floor(value).toString();
    let start = localSorobanController.COLUMNS - str.length;
    for(let i=0; i<str.length; i++){
        let digit = parseInt(str[i]);
        let col = start + i;
        if(col >= 0 && col < localSorobanController.COLUMNS){
            const maxUpper = localSorobanController.state[col].upperMax;
            const maxLower = localSorobanController.state[col].lowerMax;
            let upper = Math.floor(digit / 5);
            let lower = digit % 5;
            if(upper > maxUpper) upper = maxUpper;
            if(lower > maxLower) lower = maxLower;
            localSorobanController.state[col].upper = upper;
            localSorobanController.state[col].lower = lower;
        }
    }
    htSorobanRender();
    htSorobanUpdateDisplay();
}

function htSorobanCheckOverflow() {
    if (localSorobanController.abacusMode !== "suanpan") {
        document.getElementById('suanpanWarning')?.classList.add('hidden');
        return false;
    }
    let hasOverflow = false;
    for (let i = 0; i < localSorobanController.COLUMNS; i++) {
        let col = localSorobanController.state[i];
        if ((col.upper * 5) + col.lower > 9) { hasOverflow = true; break; }
    }
    const warnDiv = document.getElementById('suanpanWarning');
    if (warnDiv) hasOverflow ? warnDiv.classList.remove('hidden') : warnDiv.classList.add('hidden');
    return hasOverflow;
}

function htSorobanComputeDecimalValue() {
    let rawDigits = [];
    for(let i=0;i<localSorobanController.COLUMNS;i++){
        let col = localSorobanController.state[i];
        let colVal = (col.upper * 5) + col.lower;
        if (colVal > 9) colVal = 9;
        rawDigits.push(colVal);
    }
    const markerPos = localSorobanController.decimalMarkerCol;
    const integerDigits = rawDigits.slice(0, markerPos + 1);
    const fractionalDigits = rawDigits.slice(markerPos + 1);
    let intValue = 0;
    for(let d of integerDigits) intValue = intValue * 10 + d;
    let fracStr = fractionalDigits.join('');
    let divisor = Math.pow(10, fractionalDigits.length);
    let decimalResult = intValue + (fracStr === "" ? 0 : parseInt(fracStr, 10) / divisor);
    let display = fractionalDigits.length === 0 ? intValue + ".0" : intValue + "." + fracStr;
    return { display, numeric: decimalResult };
}

function htSorobanUpdateDisplay() {
    if (localSorobanController.abacusMode === 'schyoty') {
        htSchyotyUpdateDisplay();
        return;
    }
    if (localSorobanController.abacusMode === 'calculi') {
        htCalculiUpdateDisplay();
        return;
    }
    const numSpan = document.getElementById('numericValue');
    if (numSpan) numSpan.innerText = htSorobanComputeDecimalValue().display;
    htSorobanCheckOverflow();
}

function htSorobanComputeLayout() {
    if (localSorobanController.abacusMode === 'schyoty') {
        htSchyotyComputeLayout();
        return;
    }
    if (localSorobanController.abacusMode === 'calculi') {
        htCalculiComputeLayout();
        return;
    }
    if (!localSorobanController.canvas) return;
    localSorobanController.canvasWidth = localSorobanController.canvas.width;
    localSorobanController.canvasHeight = localSorobanController.canvas.height;
    let hMargin = 28;
    let totalColSpace = localSorobanController.canvasWidth - (hMargin * 2);
    localSorobanController.colWidth = totalColSpace / localSorobanController.COLUMNS;
    localSorobanController.startX = hMargin + localSorobanController.colWidth/2;
    localSorobanController.decimalTrackY = localSorobanController.canvasHeight * 0.5;
    localSorobanController.decimalTrackTop = localSorobanController.decimalTrackY - 28;
    localSorobanController.decimalTrackBottom = localSorobanController.decimalTrackY + 28;
    localSorobanController.barY = localSorobanController.decimalTrackY;
    const { upperMax, lowerMax } = htSorobanGetBeadConfig();
    const upperBaseActive = localSorobanController.decimalTrackTop - 6;
    const upperStartInactive = localSorobanController.decimalTrackTop - 38;
    const stepY = 22;
    localSorobanController.upperPositions = [];
    for (let i = 0; i < upperMax; i++) {
        let activeY = upperBaseActive - (i * stepY);
        let inactiveY = upperStartInactive - (i * stepY * 0.8);
        if (inactiveY < 18) inactiveY = 18 + i * 5;
        localSorobanController.upperPositions.push({ activeY, inactiveY });
    }
    const lowerBaseActive = localSorobanController.decimalTrackBottom + 8;
    const lowerInactiveDrop = 28;
    localSorobanController.lowerPositions = [];
    for (let i = 0; i < lowerMax; i++) {
        let activeY = lowerBaseActive + (i * stepY);
        let inactiveY = activeY + lowerInactiveDrop;
        localSorobanController.lowerPositions.push({ activeY, inactiveY });
    }
    localSorobanController.ballRadius = Math.min(localSorobanController.colWidth * 0.38, stepY * 0.45, 14);
    localSorobanController.ballRadius = Math.max(localSorobanController.ballRadius, 10);
}

function htSorobanDrawDecimalTrack() {
    if (!localSorobanController.ctx) return;
    localSorobanController.ctx.fillStyle = "#dac894";
    localSorobanController.ctx.globalAlpha = 0.4;
    localSorobanController.ctx.fillRect(5, localSorobanController.decimalTrackTop, localSorobanController.canvasWidth - 10, localSorobanController.decimalTrackBottom - localSorobanController.decimalTrackTop);
    localSorobanController.ctx.globalAlpha = 1;
    localSorobanController.ctx.strokeStyle = "#c9a05a";
    localSorobanController.ctx.lineWidth = 2;
    localSorobanController.ctx.beginPath();
    localSorobanController.ctx.moveTo(8, localSorobanController.decimalTrackY);
    localSorobanController.ctx.lineTo(localSorobanController.canvasWidth - 8, localSorobanController.decimalTrackY);
    localSorobanController.ctx.stroke();
    localSorobanController.ctx.fillStyle = '#c9a86b';
    localSorobanController.ctx.fillRect(5, localSorobanController.barY-6, localSorobanController.canvasWidth-10, 12);
    localSorobanController.ctx.fillStyle = '#e5c28e';
    localSorobanController.ctx.fillRect(5, localSorobanController.barY-4, localSorobanController.canvasWidth-10, 8);
    localSorobanController.ctx.fillStyle = '#f5e2b0';
    localSorobanController.ctx.fillRect(5, localSorobanController.barY-2, localSorobanController.canvasWidth-10, 4);
}
function htSorobanDrawDecimalMarker() {
    if (!localSorobanController.ctx) return;
    const markerX = localSorobanController.startX + localSorobanController.decimalMarkerCol * localSorobanController.colWidth;
    const markerY = localSorobanController.decimalTrackY;
    localSorobanController.ctx.beginPath();
    localSorobanController.ctx.arc(markerX, markerY, localSorobanController.ballRadius + 2, 0, Math.PI*2);
    localSorobanController.ctx.fillStyle = "#2a2a3a";
    localSorobanController.ctx.fill();
    localSorobanController.ctx.beginPath();
    localSorobanController.ctx.arc(markerX, markerY, localSorobanController.ballRadius, 0, Math.PI*2);
    localSorobanController.ctx.fillStyle = "#0a0a12";
    localSorobanController.ctx.fill();
    localSorobanController.ctx.beginPath();
    localSorobanController.ctx.arc(markerX-3, markerY-3, localSorobanController.ballRadius * 0.28, 0, Math.PI*2);
    localSorobanController.ctx.fillStyle = "#5a5a6a";
    localSorobanController.ctx.fill();
    localSorobanController.ctx.beginPath();
    localSorobanController.ctx.arc(markerX-2, markerY-2, localSorobanController.ballRadius * 0.18, 0, Math.PI*2);
    localSorobanController.ctx.fillStyle = "#aaaabb";
    localSorobanController.ctx.fill();
    localSorobanController.ctx.beginPath();
    localSorobanController.ctx.arc(markerX, markerY, localSorobanController.ballRadius + 1.5, 0, Math.PI*2);
    localSorobanController.ctx.lineWidth = 1.5;
    localSorobanController.ctx.strokeStyle = "#e6c87a";
    localSorobanController.ctx.stroke();
}
function htSorobanDrawColumn(idx) {
    if (!localSorobanController.ctx) return;
    const x = localSorobanController.startX + idx * localSorobanController.colWidth;
    const col = localSorobanController.state[idx];
    const rawValue = (col.upper * 5) + col.lower;
    const isOverflow = (localSorobanController.abacusMode === "suanpan" && rawValue > 9);
    if (isOverflow) {
        localSorobanController.ctx.fillStyle = "rgba(255, 100, 50, 0.3)";
        localSorobanController.ctx.beginPath();
        localSorobanController.ctx.ellipse(x, localSorobanController.decimalTrackY, localSorobanController.colWidth * 0.4, 35, 0, 0, Math.PI*2);
        localSorobanController.ctx.fill();
    }
    localSorobanController.ctx.beginPath();
    localSorobanController.ctx.moveTo(x, localSorobanController.margin.top - 8);
    localSorobanController.ctx.lineTo(x, localSorobanController.canvasHeight - localSorobanController.margin.bottom + 10);
    localSorobanController.ctx.lineWidth = 2.5;
    localSorobanController.ctx.strokeStyle = '#b08054';
    localSorobanController.ctx.stroke();
    for(let u = 0; u < col.upperMax; u++) {
        const isActive = (u < col.upper);
        const pos = localSorobanController.upperPositions[u];
        if (!pos) continue;
        const beadY = isActive ? pos.activeY : pos.inactiveY;
        let grad = localSorobanController.ctx.createRadialGradient(x-4, beadY-3, 3, x, beadY, localSorobanController.ballRadius);
        grad.addColorStop(0, '#f06a50');
        grad.addColorStop(1, '#c03a28');
        localSorobanController.ctx.beginPath();
        localSorobanController.ctx.arc(x, beadY, localSorobanController.ballRadius, 0, Math.PI*2);
        localSorobanController.ctx.fillStyle = grad;
        localSorobanController.ctx.fill();
        localSorobanController.ctx.strokeStyle = '#4a2018';
        localSorobanController.ctx.stroke();
        localSorobanController.ctx.beginPath();
        localSorobanController.ctx.arc(x-3, beadY-3, 3, 0, Math.PI*2);
        localSorobanController.ctx.fillStyle = '#ffead4';
        localSorobanController.ctx.fill();
    }
    for(let b=0; b<col.lowerMax; b++){
        const isActive = (b < col.lower);
        const pos = localSorobanController.lowerPositions[b];
        if (!pos) continue;
        const beadY = isActive ? pos.activeY : pos.inactiveY;
        let grad = localSorobanController.ctx.createLinearGradient(x-5, beadY-4, x+5, beadY+4);
        grad.addColorStop(0, '#7da0ae');
        grad.addColorStop(1, '#3a6068');
        localSorobanController.ctx.beginPath();
        localSorobanController.ctx.arc(x, beadY, localSorobanController.ballRadius - 0.5, 0, Math.PI*2);
        localSorobanController.ctx.fillStyle = grad;
        localSorobanController.ctx.fill();
        localSorobanController.ctx.strokeStyle = '#1a3a3a';
        localSorobanController.ctx.stroke();
        localSorobanController.ctx.beginPath();
        localSorobanController.ctx.arc(x-2.5, beadY-2.5, 2.5, 0, Math.PI*2);
        localSorobanController.ctx.fillStyle = '#c8e2ec';
        localSorobanController.ctx.fill();
    }
}
function htSorobanDrawFrameDecorations() { }
function htSorobanRender() { 
    if (localSorobanController.abacusMode === 'schyoty') {
        htSchyotyRender();
        return;
    }
    if (localSorobanController.abacusMode === 'calculi') {
        htCalculiRender();
        return;
    }
    if(!localSorobanController.ctx) return;
    localSorobanController.ctx.clearRect(0, 0, localSorobanController.canvasWidth, localSorobanController.canvasHeight);
    localSorobanController.ctx.fillStyle = '#fef5e0';
    localSorobanController.ctx.fillRect(0, 0, localSorobanController.canvasWidth, localSorobanController.canvasHeight);
    htSorobanDrawDecimalTrack();
    for(let i=0;i<localSorobanController.COLUMNS;i++) htSorobanDrawColumn(i);
    htSorobanDrawDecimalMarker();
    htSorobanDrawFrameDecorations();
}
function htSorobanGetHitRegion(mx, my) { 
    const markerX = localSorobanController.startX + localSorobanController.decimalMarkerCol * localSorobanController.colWidth;
    if (Math.hypot(mx - markerX, my - localSorobanController.decimalTrackY) < localSorobanController.ballRadius + 10) return { type: 'decimal' };
    for(let i=0;i<localSorobanController.COLUMNS;i++){
        let cx = localSorobanController.startX + i*localSorobanController.colWidth;
        if(Math.abs(mx - cx) < localSorobanController.colWidth * 0.45){
            const col = localSorobanController.state[i];
            for(let u=0; u<col.upperMax; u++){
                const pos = localSorobanController.upperPositions[u];
                if(!pos) continue;
                const y = (u < col.upper) ? pos.activeY : pos.inactiveY;
                if(Math.hypot(mx-cx, my-y) < localSorobanController.ballRadius+6) return { type: 'upper', col: i, idx: u };
            }
            for(let b=0; b<col.lowerMax; b++){
                const pos = localSorobanController.lowerPositions[b];
                if(!pos) continue;
                const y = (b < col.lower) ? pos.activeY : pos.inactiveY;
                if(Math.hypot(mx-cx, my-y) < localSorobanController.ballRadius+6) return { type: 'lower', col: i, idx: b };
            }
        }
    }
    return null;
}

function htSorobanToggleUpper(col, idx) { let c=localSorobanController.state[col]; if(idx<c.upper) c.upper=idx; else c.upper=idx+1; if(c.upper>c.upperMax)c.upper=c.upperMax; htSorobanRender(); htSorobanUpdateDisplay(); if(window.checkCurrentStepPositive) window.checkCurrentStepPositive();}
function htSorobanHandleLowerClick(col, idx) { let c=localSorobanController.state[col]; if(idx<c.lower) c.lower=idx; else c.lower=idx+1; if(c.lower>c.lowerMax)c.lower=c.lowerMax; htSorobanRender(); htSorobanUpdateDisplay(); if(window.checkCurrentStepPositive) window.checkCurrentStepPositive();}
function htSorobanReset() { 
    if (localSorobanController.abacusMode === 'schyoty') {
        htSchyotyReset();
        return;
    }
    if (localSorobanController.abacusMode === 'calculi') {
        htCalculiReset();
        return;
    }
    for(let i=0;i<localSorobanController.COLUMNS;i++){ localSorobanController.state[i].upper=0; localSorobanController.state[i].lower=0; } htSorobanRender(); htSorobanUpdateDisplay();}
function htSorobanSwitchMode(mode) { 
    if(localSorobanController.abacusMode === mode) return;
    const currentValue = htSorobanGetCurrentNumericValue();
    localSorobanController.abacusMode = mode;
    document.getElementById('btnSorobanMode')?.classList.toggle('active', mode==='soroban');
    document.getElementById('btnSuanpanMode')?.classList.toggle('active', mode==='suanpan');
    document.getElementById('btnSchyotyMode')?.classList.toggle('active', mode==='schyoty');
    document.getElementById('btnCalculiMode')?.classList.toggle('active', mode==='calculi');
    if (mode === 'schyoty') {
        htSchyotyInitState();
        htSchyotyComputeLayout();
        htSchyotySetToNumber(currentValue);
        if(window.checkCurrentStepPositive) window.checkCurrentStepPositive();
        return;
    }
    if (mode === 'calculi') {
        htCalculiInitState();
        htCalculiComputeLayout();
        if (HT_SOROBAN_LEVELS.indexOf(localSorobanController.currentLevel) > HT_SOROBAN_LEVELS.indexOf(HT_CALCULI_MAX_LEVEL)) {
            localSorobanController.currentLevel = HT_CALCULI_MAX_LEVEL;
            htSorobanSetLevelBadge(HT_CALCULI_MAX_LEVEL);
            startNewExercise();
        } else {
            htCalculiSetToNumber(currentValue);
            if(window.checkCurrentStepPositive) window.checkCurrentStepPositive();
        }
        return;
    }
    const { upperMax, lowerMax } = htSorobanGetBeadConfig();
    for(let i=0;i<localSorobanController.COLUMNS;i++){ localSorobanController.state[i].upperMax = upperMax; localSorobanController.state[i].lowerMax = lowerMax; localSorobanController.state[i].upper = 0; localSorobanController.state[i].lower = 0; }
    htSorobanSetToNumber(currentValue);
    htSorobanComputeLayout();
    htSorobanRender();
    htSorobanUpdateDisplay();
    if(window.checkCurrentStepPositive) window.checkCurrentStepPositive();
}

function setupEvents() { const canvas = localSorobanController.canvas; const getCoords = (e) => { const rect = canvas.getBoundingClientRect(); const scaleX = canvas.width/rect.width; const scaleY = canvas.height/rect.height; let cx, cy; if(e.touches){ cx=e.touches[0].clientX; cy=e.touches[0].clientY; e.preventDefault(); } else { cx=e.clientX; cy=e.clientY; } return { x: (cx-rect.left)*scaleX, y: (cy-rect.top)*scaleY }; }; canvas.onmousedown = (e) => { if (localSorobanController.abacusMode === 'schyoty') { htSchyotyHandleCanvasStart(e); return; } if (localSorobanController.abacusMode === 'calculi') { htCalculiHandleCanvasStart(e); return; } const {x,y}=getCoords(e); const hit=htSorobanGetHitRegion(x,y); if(hit?.type==='decimal') return; if(!localSorobanController.finalCongratsShown) setControlButtonsVisibility(false); if(hit?.type==='upper') htSorobanToggleUpper(hit.col, hit.idx); if(hit?.type==='lower') htSorobanHandleLowerClick(hit.col, hit.idx); }; canvas.ontouchstart = (e) => { e.preventDefault(); if (localSorobanController.abacusMode === 'schyoty') { htSchyotyHandleCanvasStart(e); return; } if (localSorobanController.abacusMode === 'calculi') { htCalculiHandleCanvasStart(e); return; } const {x,y}=getCoords(e); const hit=htSorobanGetHitRegion(x,y); if(!localSorobanController.finalCongratsShown) setControlButtonsVisibility(false); if(hit?.type==='upper') htSorobanToggleUpper(hit.col,hit.idx); if(hit?.type==='lower') htSorobanHandleLowerClick(hit.col,hit.idx); };}
function initAbacus() { localSorobanController.canvas = document.getElementById('sorobanCanvas'); if(!localSorobanController.canvas) return; localSorobanController.ctx = localSorobanController.canvas.getContext('2d'); htSorobanInitState(); htSorobanComputeLayout(); setupEvents(); htSorobanRender(); htSorobanUpdateDisplay(); window.addEventListener('resize', () => { htSorobanComputeLayout(); htSorobanRender(); }); }

// ----- Schyoty (счёты) Mode -----

var HT_SCHYOTY_ROWS = 9;
var HT_SCHYOTY_BEADS_PER_ROW = 10;

function htSchyotyInitState() {
    localSorobanController.schyotyState = new Array(HT_SCHYOTY_ROWS).fill(0);
}

function htSchyotyComputeLayout() {
    const topMargin = 20;
    const bottomMargin = 30;
    const rowSpacing = (localSorobanController.canvasHeight - topMargin - bottomMargin) / (HT_SCHYOTY_ROWS - 1);
    localSorobanController.schyotyRowY = [];
    for (let r = 0; r < HT_SCHYOTY_ROWS; r++) {
        localSorobanController.schyotyRowY.push(localSorobanController.canvasHeight - bottomMargin - r * rowSpacing);
    }
    const wireL = localSorobanController.schyotyWireL;
    const wireR = localSorobanController.canvasWidth - wireL;
    const beadSpace = (wireR - wireL) / (HT_SCHYOTY_BEADS_PER_ROW + 1);
    localSorobanController.schyotyBeadR = Math.min(beadSpace * 0.4, rowSpacing * 0.4, 18);
    localSorobanController.schyotyBeadR = Math.max(localSorobanController.schyotyBeadR, 8);
    localSorobanController.schyotyBeadStep = localSorobanController.schyotyBeadR * 2;
    localSorobanController.schyotyActiveX0 = wireL + localSorobanController.schyotyBeadR + 2;
    localSorobanController.schyotyInactiveX0 = wireR - localSorobanController.schyotyBeadR - 2;
}

function htSchyotyRender() {
    const ctx = localSorobanController.ctx;
    if (!ctx) return;
    ctx.clearRect(0, 0, localSorobanController.canvasWidth, localSorobanController.canvasHeight);
    ctx.fillStyle = '#fef7e0';
    ctx.fillRect(0, 0, localSorobanController.canvasWidth, localSorobanController.canvasHeight);
    ctx.shadowBlur = 0;
    const wireL = localSorobanController.schyotyWireL;
    const wireR = localSorobanController.canvasWidth - wireL;
    for (let r = 0; r < HT_SCHYOTY_ROWS; r++) {
        const y = localSorobanController.schyotyRowY[r];
        ctx.beginPath();
        ctx.moveTo(wireL, y);
        ctx.lineTo(wireR, y);
        ctx.strokeStyle = '#5a4030';
        ctx.lineWidth = 2;
        ctx.stroke();
        const cnt = localSorobanController.schyotyState[r];
        for (let p = 0; p < cnt; p++) {
            const x = localSorobanController.schyotyActiveX0 + p * localSorobanController.schyotyBeadStep;
            htSchyotyDrawBead(ctx, x, y, true, p);
        }
        for (let p = 0; p < HT_SCHYOTY_BEADS_PER_ROW - cnt; p++) {
            const x = localSorobanController.schyotyInactiveX0 - p * localSorobanController.schyotyBeadStep;
            htSchyotyDrawBead(ctx, x, y, false, 9 - p);
        }
    }
}

function htSchyotyDrawBead(ctx, x, y, active, idx) {
    const r = localSorobanController.schyotyBeadR;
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
    ctx.fillStyle = isSpecial ? (active ? 'rgba(230,230,230,0.6)' : 'rgba(180,180,180,0.35)') : (active ? 'rgba(255,235,190,0.6)' : 'rgba(240,225,205,0.35)');
    ctx.fill();
}

function htSchyotyGetNumericValue() {
    let value = 0;
    for (let r = 0; r < HT_SCHYOTY_ROWS; r++) {
        value += localSorobanController.schyotyState[r] * Math.pow(10, r);
    }
    return value;
}

function htSchyotySetToNumber(value) {
    if (isNaN(value)) value = 0;
    const str = Math.floor(value).toString();
    for (let r = 0; r < HT_SCHYOTY_ROWS; r++) {
        const digitIdx = str.length - 1 - r;
        localSorobanController.schyotyState[r] = digitIdx >= 0 ? parseInt(str[digitIdx]) : 0;
    }
    htSchyotyRender();
    htSorobanUpdateDisplay();
}

function htSchyotyGetHitRegion(mouseX, mouseY) {
    const r = localSorobanController.schyotyBeadR;
    for (let row = 0; row < HT_SCHYOTY_ROWS; row++) {
        const y = localSorobanController.schyotyRowY[row];
        if (Math.abs(mouseY - y) > r + 10) continue;
        const cnt = localSorobanController.schyotyState[row];
        for (let p = 0; p < cnt; p++) {
            const x = localSorobanController.schyotyActiveX0 + p * localSorobanController.schyotyBeadStep;
            if (Math.abs(mouseX - x) < r + 4 && Math.hypot(mouseX - x, mouseY - y) < r + 4) {
                return { type: 'schyoty', row: row, position: p, isActive: true };
            }
        }
        for (let p = 0; p < HT_SCHYOTY_BEADS_PER_ROW - cnt; p++) {
            const x = localSorobanController.schyotyInactiveX0 - p * localSorobanController.schyotyBeadStep;
            if (Math.abs(mouseX - x) < r + 4 && Math.hypot(mouseX - x, mouseY - y) < r + 4) {
                return { type: 'schyoty', row: row, position: p, isActive: false };
            }
        }
    }
    return null;
}

function htSchyotyHandleClick(hit) {
    const row = hit.row;
    const cnt = localSorobanController.schyotyState[row];
    if (hit.isActive) {
        localSorobanController.schyotyState[row] = hit.position;
    } else {
        const inactiveCount = HT_SCHYOTY_BEADS_PER_ROW - cnt;
        const beadsFromRight = hit.position;
        localSorobanController.schyotyState[row] = cnt + (inactiveCount - beadsFromRight);
    }
    htSchyotyRender();
    htSorobanUpdateDisplay();
    if (window.checkCurrentStepPositive) window.checkCurrentStepPositive();
}

function htSchyotyUpdateDisplay() {
    const numSpan = document.getElementById('numericValue');
    if (numSpan) {
        numSpan.innerText = htSchyotyGetNumericValue().toString();
    }
}

function htSchyotyReset() {
    htSchyotyInitState();
    htSchyotyRender();
    htSorobanUpdateDisplay();
}

function htSchyotyHandleCanvasStart(e) {
    if (!localSorobanController.canvas) return;
    const rect = localSorobanController.canvas.getBoundingClientRect();
    const scaleX = localSorobanController.canvas.width / rect.width;
    const scaleY = localSorobanController.canvas.height / rect.height;
    let clientX, clientY;
    if (e.touches) {
        clientX = e.touches[0].clientX;
        clientY = e.touches[0].clientY;
        e.preventDefault();
    } else {
        clientX = e.clientX;
        clientY = e.clientY;
    }
    const canvasX = (clientX - rect.left) * scaleX;
    const canvasY = (clientY - rect.top) * scaleY;
    const hit = htSchyotyGetHitRegion(canvasX, canvasY);
    if (hit) {
        if (!localSorobanController.finalCongratsShown) setControlButtonsVisibility(false);
        htSchyotyHandleClick(hit);
    }
}

// ----- Calculi (Roman abacus) Mode -----
// Same design as "Roman abacus" (1aacf33a): six columns headed by Roman
// numerals, one upper marker worth 5 and four lower markers worth 1.

var HT_CALCULI_HEADINGS = ["(((I)))", "((I))", "(I)", "C", "X", "I"];
var HT_CALCULI_PLACES = [100000, 10000, 1000, 100, 10, 1];
var HT_CALCULI_COLUMNS = HT_CALCULI_HEADINGS.length;
var HT_CALCULI_MAX_LEVEL = "hundredThousands";
var HT_SOROBAN_LEVELS = ["units", "tens", "hundreds", "thousands", "tenThousands",
    "hundredThousands", "millions", "tenMillions", "hundredMillions"];

function htCalculiInitState() {
    localSorobanController.calculiState = [];
    for (let c = 0; c < HT_CALCULI_COLUMNS; c++) {
        localSorobanController.calculiState.push({ upper: 0, lower: 0 });
    }
}

function htCalculiComputeLayout() {
    if (!localSorobanController.canvas) return;
    const W = localSorobanController.canvasWidth = localSorobanController.canvas.width;
    const H = localSorobanController.canvasHeight = localSorobanController.canvas.height;
    const hMargin = 24;
    localSorobanController.colWidth = (W - hMargin * 2) / HT_CALCULI_COLUMNS;
    localSorobanController.startX = hMargin + localSorobanController.colWidth / 2;
    localSorobanController.decimalTrackY = H * 0.5;
    localSorobanController.decimalTrackTop = localSorobanController.decimalTrackY - 30;
    localSorobanController.decimalTrackBottom = localSorobanController.decimalTrackY + 30;
    localSorobanController.barY = localSorobanController.decimalTrackY;
    const verticalStep = 26;
    const upperBaseActive = localSorobanController.decimalTrackTop - 8;
    const upperStartInactive = Math.max(localSorobanController.decimalTrackTop - 52, 20);
    localSorobanController.upperPositions = [{ activeY: upperBaseActive, inactiveY: upperStartInactive }];
    const lowerBaseActive = localSorobanController.decimalTrackBottom + 8;
    localSorobanController.lowerPositions = [];
    for (let b = 0; b < 4; b++) {
        const activeY = lowerBaseActive + b * verticalStep;
        localSorobanController.lowerPositions.push({ activeY, inactiveY: activeY + 30 });
    }
    localSorobanController.ballRadius = Math.max(
        Math.min(localSorobanController.colWidth * 0.38, verticalStep * 0.45, 13), 9);
}

function htCalculiRender() {
    const ctx = localSorobanController.ctx;
    if (!ctx) return;
    const W = localSorobanController.canvasWidth;
    const H = localSorobanController.canvasHeight;
    ctx.clearRect(0, 0, W, H);
    ctx.shadowBlur = 0;
    ctx.fillStyle = '#fef5e0';
    ctx.fillRect(0, 0, W, H);
    ctx.globalAlpha = 0.2;
    for (let i = 0; i < 60; i++) {
        ctx.beginPath();
        ctx.moveTo(0, i * 8);
        ctx.lineTo(W, i * 8 + 3);
        ctx.lineWidth = 1;
        ctx.strokeStyle = '#c8b280';
        ctx.stroke();
    }
    ctx.globalAlpha = 1;

    ctx.fillStyle = "#dac894";
    ctx.globalAlpha = 0.4;
    ctx.fillRect(6, localSorobanController.decimalTrackTop, W - 12,
        localSorobanController.decimalTrackBottom - localSorobanController.decimalTrackTop);
    ctx.globalAlpha = 1;
    ctx.strokeStyle = "#b59762";
    ctx.lineWidth = 2;
    ctx.strokeRect(7, localSorobanController.decimalTrackTop + 2, W - 14,
        (localSorobanController.decimalTrackBottom - localSorobanController.decimalTrackTop) - 4);
    ctx.fillStyle = '#c9a86b';
    ctx.fillRect(5, localSorobanController.barY - 6, W - 10, 12);
    ctx.fillStyle = '#e5c28e';
    ctx.fillRect(5, localSorobanController.barY - 4, W - 10, 8);
    ctx.fillStyle = '#f5e2b0';
    ctx.fillRect(5, localSorobanController.barY - 2, W - 10, 4);

    ctx.textAlign = 'center';
    ctx.textBaseline = 'middle';
    for (let c = 0; c < HT_CALCULI_COLUMNS; c++) {
        const x = localSorobanController.startX + c * localSorobanController.colWidth;
        ctx.font = 'bold 16px Georgia, "Times New Roman", serif';
        ctx.fillStyle = '#40280f';
        ctx.fillText(HT_CALCULI_HEADINGS[c], x, 36);
        ctx.font = '10px Verdana, sans-serif';
        ctx.fillStyle = '#7a4a24';
        ctx.fillText(HT_CALCULI_PLACES[c].toString(), x, 56);
    }

    const radius = localSorobanController.ballRadius;
    const upPos = localSorobanController.upperPositions[0];
    for (let c = 0; c < HT_CALCULI_COLUMNS; c++) {
        const x = localSorobanController.startX + c * localSorobanController.colWidth;
        const col = localSorobanController.calculiState[c];
        ctx.beginPath();
        ctx.moveTo(x, 78);
        ctx.lineTo(x, H - 28);
        ctx.lineWidth = 3;
        ctx.strokeStyle = '#b08054';
        ctx.stroke();
        ctx.beginPath();
        ctx.moveTo(x - 1, 76);
        ctx.lineTo(x - 1, H - 26);
        ctx.lineWidth = 1.5;
        ctx.strokeStyle = '#e9c48b';
        ctx.stroke();

        if (upPos) {
            const beadY = col.upper > 0 ? upPos.activeY : upPos.inactiveY;
            const gradUp = ctx.createRadialGradient(x - 4, beadY - 3, 3, x, beadY, radius);
            gradUp.addColorStop(0, '#f06a50');
            gradUp.addColorStop(1, '#c03a28');
            ctx.beginPath();
            ctx.arc(x, beadY, radius, 0, Math.PI * 2);
            ctx.fillStyle = gradUp;
            ctx.fill();
            ctx.strokeStyle = '#4a2018';
            ctx.lineWidth = 1.5;
            ctx.stroke();
            ctx.beginPath();
            ctx.arc(x - 3, beadY - 3, 3, 0, Math.PI * 2);
            ctx.fillStyle = '#ffead4';
            ctx.fill();
        }

        for (let b = 0; b < 4; b++) {
            const pos = localSorobanController.lowerPositions[b];
            if (!pos) continue;
            const beadY = b < col.lower ? pos.activeY : pos.inactiveY;
            const gradLow = ctx.createLinearGradient(x - 5, beadY - 4, x + 5, beadY + 4);
            gradLow.addColorStop(0, '#7da0ae');
            gradLow.addColorStop(1, '#3a6068');
            ctx.beginPath();
            ctx.arc(x, beadY, radius - 0.5, 0, Math.PI * 2);
            ctx.fillStyle = gradLow;
            ctx.fill();
            ctx.strokeStyle = '#1a3a3a';
            ctx.lineWidth = 1.2;
            ctx.stroke();
            ctx.beginPath();
            ctx.arc(x - 2.5, beadY - 2.5, 2.5, 0, Math.PI * 2);
            ctx.fillStyle = '#c8e2ec';
            ctx.fill();
        }
    }

    ctx.strokeStyle = '#f9eec7';
    ctx.lineWidth = 2.5;
    ctx.strokeRect(5, 5, W - 10, H - 10);
    ctx.strokeStyle = '#b48b5a';
    ctx.lineWidth = 1.8;
    ctx.strokeRect(3, 3, W - 6, H - 6);
}

function htCalculiGetNumericValue() {
    let value = 0;
    for (let c = 0; c < HT_CALCULI_COLUMNS; c++) {
        const col = localSorobanController.calculiState[c];
        value += (col.upper * 5 + col.lower) * HT_CALCULI_PLACES[c];
    }
    return value;
}

function htCalculiSetToNumber(value) {
    if (isNaN(value)) value = 0;
    const str = Math.floor(Math.max(0, value)).toString().padStart(HT_CALCULI_COLUMNS, '0');
    for (let c = 0; c < HT_CALCULI_COLUMNS; c++) {
        const digit = parseInt(str[str.length - HT_CALCULI_COLUMNS + c]) || 0;
        localSorobanController.calculiState[c].upper = Math.floor(digit / 5);
        localSorobanController.calculiState[c].lower = digit % 5;
    }
    htCalculiRender();
    htSorobanUpdateDisplay();
}

function htCalculiGetHitRegion(mouseX, mouseY) {
    let colIdx = -1;
    for (let c = 0; c < HT_CALCULI_COLUMNS; c++) {
        const centerX = localSorobanController.startX + c * localSorobanController.colWidth;
        if (Math.abs(mouseX - centerX) < localSorobanController.colWidth * 0.45) {
            colIdx = c;
            break;
        }
    }
    if (colIdx === -1) return null;
    const col = localSorobanController.calculiState[colIdx];
    const centerX = localSorobanController.startX + colIdx * localSorobanController.colWidth;
    const radius = localSorobanController.ballRadius;
    const upPos = localSorobanController.upperPositions[0];
    if (upPos) {
        const beadY = col.upper > 0 ? upPos.activeY : upPos.inactiveY;
        if (Math.abs(mouseY - beadY) < radius + 8 && Math.hypot(mouseX - centerX, mouseY - beadY) < radius + 6) {
            if (mouseY < localSorobanController.decimalTrackTop - 2) {
                return { type: 'upper', col: colIdx, beadIdx: 0 };
            }
        }
    }
    for (let b = 0; b < 4; b++) {
        const pos = localSorobanController.lowerPositions[b];
        if (!pos) continue;
        const beadY = b < col.lower ? pos.activeY : pos.inactiveY;
        if (Math.abs(mouseY - beadY) < radius + 8 && Math.hypot(mouseX - centerX, mouseY - beadY) < radius + 6) {
            if (mouseY > localSorobanController.decimalTrackBottom + 2) {
                return { type: 'lower', col: colIdx, beadIdx: b };
            }
        }
    }
    return null;
}

function htCalculiHandleClick(hit) {
    const col = localSorobanController.calculiState[hit.col];
    if (hit.type === 'upper') {
        col.upper = col.upper > 0 ? 0 : 1;
    } else if (hit.type === 'lower') {
        col.lower = hit.beadIdx < col.lower ? hit.beadIdx : Math.min(hit.beadIdx + 1, 4);
    }
    htCalculiRender();
    htSorobanUpdateDisplay();
    if (window.checkCurrentStepPositive) window.checkCurrentStepPositive();
}

function htCalculiUpdateDisplay() {
    const numSpan = document.getElementById('numericValue');
    if (numSpan) numSpan.innerText = htCalculiGetNumericValue().toString();
    const warnDiv = document.getElementById('suanpanWarning');
    if (warnDiv) warnDiv.classList.add('hidden');
}

function htCalculiReset() {
    htCalculiInitState();
    htCalculiRender();
    htSorobanUpdateDisplay();
}

function htCalculiHandleCanvasStart(e) {
    if (!localSorobanController.canvas) return;
    const rect = localSorobanController.canvas.getBoundingClientRect();
    const scaleX = localSorobanController.canvas.width / rect.width;
    const scaleY = localSorobanController.canvas.height / rect.height;
    let clientX, clientY;
    if (e.touches) {
        clientX = e.touches[0].clientX;
        clientY = e.touches[0].clientY;
        e.preventDefault();
    } else {
        clientX = e.clientX;
        clientY = e.clientY;
    }
    const canvasX = (clientX - rect.left) * scaleX;
    const canvasY = (clientY - rect.top) * scaleY;
    const hit = htCalculiGetHitRegion(canvasX, canvasY);
    if (hit) {
        if (!localSorobanController.finalCongratsShown) setControlButtonsVisibility(false);
        htCalculiHandleClick(hit);
    }
}

// ================ TUTOR WITH 9 LEVELS & FIXED CARRY (NO EXTRA STEPS) ================
function getAbacusValue() { return htSorobanGetCurrentNumericValue(); }
function setAbacusToNumber(val) { htSorobanSetToNumber(val); }

function generateRandomNumbersByLevel() {
    if (localSorobanController.currentLevel === "units") {
        return { a: Math.floor(Math.random() * 10), b: Math.floor(Math.random() * 10) };
    } else if (localSorobanController.currentLevel === "tens") {
        return { a: Math.floor(Math.random() * 99) + 1, b: Math.floor(Math.random() * 99) + 1 };
    } else if (localSorobanController.currentLevel === "hundreds") {
        return { a: Math.floor(Math.random() * 900) + 100, b: Math.floor(Math.random() * 900) + 100 };
    } else if (localSorobanController.currentLevel === "thousands") {
        return { a: Math.floor(Math.random() * 9000) + 1000, b: Math.floor(Math.random() * 9000) + 1000 };
    } else if (localSorobanController.currentLevel === "tenThousands") {
        return { a: Math.floor(Math.random() * 10000) + 10000, b: Math.floor(Math.random() * 10000) + 10000 };
    } else if (localSorobanController.currentLevel === "hundredThousands") {
        return { a: Math.floor(Math.random() * 100000) + 100000, b: Math.floor(Math.random() * 100000) + 100000 };
    } else if (localSorobanController.currentLevel === "millions") {
        return { a: Math.floor(Math.random() * 1000000) + 1000000, b: Math.floor(Math.random() * 1000000) + 1000000 };
    } else if (localSorobanController.currentLevel === "tenMillions") {
        return { a: Math.floor(Math.random() * 10000000) + 10000000, b: Math.floor(Math.random() * 10000000) + 10000000 };
    } else {
        return { a: Math.floor(Math.random() * 100000000) + 100000000, b: Math.floor(Math.random() * 100000000) + 100000000 };
    }
}

function buildStepsForNumbers(a, b) {
    const stepsList = [];
    
    let maxDigits, placeNames, multipliers;
    
    if (localSorobanController.currentLevel === "units") {
        maxDigits = 1;
        placeNames = [localSorobanController.TextManager.getUnitUnits()];
        multipliers = [1];
    } else if (localSorobanController.currentLevel === "tens") {
        maxDigits = 2;
        placeNames = [localSorobanController.TextManager.getUnitUnits(), localSorobanController.TextManager.getUnitTens()];
        multipliers = [1, 10];
    } else if (localSorobanController.currentLevel === "hundreds") {
        maxDigits = 3;
        placeNames = [localSorobanController.TextManager.getUnitUnits(), localSorobanController.TextManager.getUnitTens(), localSorobanController.TextManager.getUnitHundreds()];
        multipliers = [1, 10, 100];
    } else if (localSorobanController.currentLevel === "thousands") {
        maxDigits = 4;
        placeNames = [localSorobanController.TextManager.getUnitUnits(), localSorobanController.TextManager.getUnitTens(), localSorobanController.TextManager.getUnitHundreds(), localSorobanController.TextManager.getUnitThousands()];
        multipliers = [1, 10, 100, 1000];
    } else if (localSorobanController.currentLevel === "tenThousands") {
        maxDigits = 5;
        placeNames = [localSorobanController.TextManager.getUnitUnits(), localSorobanController.TextManager.getUnitTens(), localSorobanController.TextManager.getUnitHundreds(), localSorobanController.TextManager.getUnitThousands(), localSorobanController.TextManager.getUnitTenThousands()];
        multipliers = [1, 10, 100, 1000, 10000];
    } else if (localSorobanController.currentLevel === "hundredThousands") {
        maxDigits = 6;
        placeNames = [localSorobanController.TextManager.getUnitUnits(), localSorobanController.TextManager.getUnitTens(), localSorobanController.TextManager.getUnitHundreds(), localSorobanController.TextManager.getUnitThousands(), localSorobanController.TextManager.getUnitTenThousands(), localSorobanController.TextManager.getUnitHundredThousands()];
        multipliers = [1, 10, 100, 1000, 10000, 100000];
    } else if (localSorobanController.currentLevel === "millions") {
        maxDigits = 7;
        placeNames = [localSorobanController.TextManager.getUnitUnits(), localSorobanController.TextManager.getUnitTens(), localSorobanController.TextManager.getUnitHundreds(), localSorobanController.TextManager.getUnitThousands(), localSorobanController.TextManager.getUnitTenThousands(), localSorobanController.TextManager.getUnitHundredThousands(), localSorobanController.TextManager.getUnitMillions()];
        multipliers = [1, 10, 100, 1000, 10000, 100000, 1000000];
    } else if (localSorobanController.currentLevel === "tenMillions") {
        maxDigits = 8;
        placeNames = [localSorobanController.TextManager.getUnitUnits(), localSorobanController.TextManager.getUnitTens(), localSorobanController.TextManager.getUnitHundreds(), localSorobanController.TextManager.getUnitThousands(), localSorobanController.TextManager.getUnitTenThousands(), localSorobanController.TextManager.getUnitHundredThousands(), localSorobanController.TextManager.getUnitMillions(), localSorobanController.TextManager.getTenMillions()];
        multipliers = [1, 10, 100, 1000, 10000, 100000, 1000000, 10000000];
    } else {
        maxDigits = 9;
        placeNames = [localSorobanController.TextManager.getUnitUnits(), localSorobanController.TextManager.getUnitTens(), localSorobanController.TextManager.getUnitHundreds(), localSorobanController.TextManager.getUnitThousands(), localSorobanController.TextManager.getUnitTenThousands(), localSorobanController.TextManager.getUnitHundredThousands(), localSorobanController.TextManager.getUnitMillions(), localSorobanController.TextManager.getTenMillions(), localSorobanController.TextManager.getHundredMillions()];
        multipliers = [1, 10, 100, 1000, 10000, 100000, 1000000, 10000000, 100000000];
    }
    
    let placeDescription = placeNames.slice().reverse().join(', ');
    stepsList.push({
        instruction: localSorobanController.TextManager.getStep1Instruction(localSorobanController.TextManager.formatNumber(a), placeDescription),
        targetValue: a
    });
    
    let currentValue = a;
    
    // Process ONLY digits where b has a non-zero digit
    // The carry is handled within the same step and does NOT generate additional steps
    for (let p = 0; p < maxDigits; p++) {
        const digitB = Math.floor(b / multipliers[p]) % 10;
        
        // Skip if this digit of b is 0 (no addition needed in this column)
        if (digitB === 0) continue;
        
        const digitA = Math.floor(currentValue / multipliers[p]) % 10;
        const total = digitA + digitB;
        
        if (total < 10) {
            // Simple addition
            currentValue += digitB * multipliers[p];
            stepsList.push({
                instruction: localSorobanController.TextManager.getSimpleAddInstruction(placeNames[p], digitB, localSorobanController.TextManager.formatNumber(currentValue)),
                targetValue: currentValue
            });
        } else {
            // Carry needed - user performs carry operation in ONE step
            const complement = 10 - digitB;
            const newValue = currentValue + (multipliers[p] * 10) - (complement * multipliers[p]);
            const nextPlace = placeNames[p+1] || (p+1 < placeNames.length ? placeNames[p+1] : localSorobanController.TextManager.getNextText());
            
            stepsList.push({
                instruction: localSorobanController.TextManager.getCarryInstruction(placeNames[p], digitB, digitA, total, nextPlace, complement, localSorobanController.TextManager.formatNumber(newValue)),
                targetValue: newValue
            });
            currentValue = newValue;
        }
    }
    
    // Final verification step
    stepsList.push({
        instruction: localSorobanController.TextManager.getFinalInstruction(localSorobanController.TextManager.formatNumber(a), localSorobanController.TextManager.formatNumber(b), localSorobanController.TextManager.formatNumber(a+b)),
        targetValue: a + b
    });
    
    return stepsList;
}

function setControlButtonsVisibility(show) {
    const resetTutorBtn = document.getElementById('resetTutorBtn');
    const nextLevelBtn = document.getElementById('nextLevelBtn');
    if (show) {
        resetTutorBtn.classList.remove('hidden');
        nextLevelBtn.classList.remove('hidden');
    } else {
        resetTutorBtn.classList.add('hidden');
        nextLevelBtn.classList.add('hidden');
    }
}

function setControlStepVisibility(show) {
    const nextLevelBtn = document.getElementById('nextStepBtn');
    if (show) {
        nextLevelBtn.classList.remove('hidden');
    } else {
        nextLevelBtn.classList.add('hidden');
    }
}

function startNewExercise() {
    localSorobanController.finalCongratsShown = false;
    localSorobanController.exerciseStarted = false;
    const nums = generateRandomNumbersByLevel();
    localSorobanController.currentExercise = { a: nums.a, b: nums.b, expected: nums.a + nums.b };
    document.getElementById('problemDisplay').innerHTML = `${localSorobanController.TextManager.formatNumber(localSorobanController.currentExercise.a)} + ${localSorobanController.TextManager.formatNumber(localSorobanController.currentExercise.b)}`;
    setAbacusToNumber(0);
    localSorobanController.steps = buildStepsForNumbers(localSorobanController.currentExercise.a, localSorobanController.currentExercise.b);
    localSorobanController.currentStepIdx = 0;
    localSorobanController.stepCompleted = false;
    document.getElementById('stepMessage').innerHTML = `${localSorobanController.TextManager.getStepPrefix()} ${localSorobanController.steps[0].instruction}`;
    document.getElementById('stepStatus').innerHTML = localSorobanController.TextManager.getStepStatus(1, localSorobanController.steps.length);
    document.getElementById('feedbackArea').innerHTML = '';
    setControlButtonsVisibility(true);
    setControlStepVisibility(true);
}

function resetTutorToStepOne() {
    localSorobanController.finalCongratsShown = false;
    localSorobanController.exerciseStarted = false;
    setAbacusToNumber(0);
    localSorobanController.steps = buildStepsForNumbers(localSorobanController.currentExercise.a, localSorobanController.currentExercise.b);
    localSorobanController.currentStepIdx = 0;
    localSorobanController.stepCompleted = false;
    document.getElementById('stepMessage').innerHTML = `${localSorobanController.TextManager.getStepPrefix()} ${localSorobanController.steps[0].instruction}`;
    document.getElementById('stepStatus').innerHTML = localSorobanController.TextManager.getStepStatus(1, localSorobanController.steps.length);
    document.getElementById('feedbackArea').innerHTML = '';
    setControlButtonsVisibility(true);
    setControlStepVisibility(true);
}

function htSorobanSetLevelBadge(level) {
    const T = localSorobanController.TextManager;
    const badges = {
        "units": ['🔢 ' + T.getUnitUnits(), "#ffb347"],
        "tens": ['🔟 ' + T.getUnitTens(), "#4caf50"],
        "hundreds": ['🏆 ' + T.getUnitHundreds(), "#ff7043"],
        "thousands": ['🔥 ' + T.getUnitThousands(), "#9c27b0"],
        "tenThousands": ['💎 ' + T.getUnitTenThousands(), "#e91e63"],
        "hundredThousands": ['🌟 ' + T.getUnitHundredThousands(), "#00bcd4"],
        "millions": ['💰 ' + T.getUnitMillions(), "#ff9800"],
        "tenMillions": ['💎 ' + T.getUnitTenMillions(), "#9c27b0"],
        "hundredMillions": ['👑 ' + T.getUnitHundredMillions(), "#f44336"]
    };
    const badge = badges[level];
    if (!badge) return;
    document.getElementById('levelBadge').innerHTML = badge[0];
    document.getElementById('levelBadge').style.background = badge[1];
}

function toggleLevel() {
    if (localSorobanController.currentLevel === "units") {
        localSorobanController.currentLevel = "tens";
        htSorobanSetLevelBadge("tens");
    } else if (localSorobanController.currentLevel === "tens") {
        localSorobanController.currentLevel = "hundreds";
        htSorobanSetLevelBadge("hundreds");
    } else if (localSorobanController.currentLevel === "hundreds") {
        localSorobanController.currentLevel = "thousands";
        htSorobanSetLevelBadge("thousands");
    } else if (localSorobanController.currentLevel === "thousands") {
        localSorobanController.currentLevel = "tenThousands";
        htSorobanSetLevelBadge("tenThousands");
    } else if (localSorobanController.currentLevel === "tenThousands") {
        localSorobanController.currentLevel = "hundredThousands";
        htSorobanSetLevelBadge("hundredThousands");
    } else if (localSorobanController.currentLevel === "hundredThousands" && localSorobanController.abacusMode === "calculi") {
        localSorobanController.currentLevel = "units";
        htSorobanSetLevelBadge("units");
        document.getElementById('feedbackArea').innerHTML = `<div class="congrats">${localSorobanController.TextManager.getFinalLevelMessage()}</div>`;
    } else if (localSorobanController.currentLevel === "hundredThousands") {
        localSorobanController.currentLevel = "millions";
        htSorobanSetLevelBadge("millions");
    } else if (localSorobanController.currentLevel === "millions") {
        localSorobanController.currentLevel = "tenMillions";
        htSorobanSetLevelBadge("tenMillions");
    } else if (localSorobanController.currentLevel === "tenMillions") {
        localSorobanController.currentLevel = "hundredMillions";
        htSorobanSetLevelBadge("hundredMillions");
    } else {
        localSorobanController.currentLevel = "units";
        htSorobanSetLevelBadge("units");
        document.getElementById('feedbackArea').innerHTML = `<div class="congrats">${localSorobanController.TextManager.getFinalLevelMessage()}</div>`;
    }
    startNewExercise();
}

window.checkCurrentStepPositive = function() {
    if (localSorobanController.currentStepIdx >= localSorobanController.steps.length) return;
    const currentVal = getAbacusValue();
    const step = localSorobanController.steps[localSorobanController.currentStepIdx];
    
    if (currentVal === step.targetValue) {
        if (!localSorobanController.stepCompleted) {
            localSorobanController.stepCompleted = true;
            if (localSorobanController.currentStepIdx === localSorobanController.steps.length - 1) {
                if (!localSorobanController.finalCongratsShown) {
                    localSorobanController.finalCongratsShown = true;
                    document.getElementById('feedbackArea').innerHTML = `<div class="congrats">${localSorobanController.TextManager.getPerfectMessage(localSorobanController.TextManager.formatNumber(localSorobanController.currentExercise.a), localSorobanController.TextManager.formatNumber(localSorobanController.currentExercise.b), localSorobanController.TextManager.formatNumber(localSorobanController.currentExercise.expected))}</div>`;
                    setControlButtonsVisibility(true);
                    setControlStepVisibility(false);
                }
            } else {
                document.getElementById('feedbackArea').innerHTML = `<div class="success-message">${localSorobanController.TextManager.getCorrectMessage()}</div>`;
            }
        }
    } else {
        localSorobanController.stepCompleted = false;
        if (document.getElementById('feedbackArea').innerHTML && 
            !document.getElementById('feedbackArea').innerHTML.includes('PERFECT') &&
            !document.getElementById('feedbackArea').innerHTML.includes('Correct')) {
            document.getElementById('feedbackArea').innerHTML = '';
        }
    }
};

function nextStep() {
    const currentVal = getAbacusValue();
    const currentStepTarget = localSorobanController.steps[localSorobanController.currentStepIdx]?.targetValue;
    
    if (currentVal !== currentStepTarget) {
        return;
    }
    
    if (!localSorobanController.exerciseStarted && localSorobanController.currentStepIdx === 0) {
        localSorobanController.exerciseStarted = true;
        setControlButtonsVisibility(false);
    }
    
    if (localSorobanController.currentStepIdx + 1 < localSorobanController.steps.length) {
        localSorobanController.currentStepIdx++;
        localSorobanController.stepCompleted = false;
        document.getElementById('stepMessage').innerHTML = `${localSorobanController.TextManager.getStepPrefix()} ${localSorobanController.steps[localSorobanController.currentStepIdx].instruction}`;
        document.getElementById('stepStatus').innerHTML = localSorobanController.TextManager.getStepStatus(localSorobanController.currentStepIdx+1, localSorobanController.steps.length);
        document.getElementById('feedbackArea').innerHTML = '';
        setTimeout(() => window.checkCurrentStepPositive(), 50);
    } else {
        if (currentVal === localSorobanController.currentExercise.expected && !localSorobanController.finalCongratsShown) {
            localSorobanController.finalCongratsShown = true;
            document.getElementById('feedbackArea').innerHTML = `<div class="congrats">${localSorobanController.TextManager.getCongratsMessage(localSorobanController.TextManager.formatNumber(localSorobanController.currentExercise.a), localSorobanController.TextManager.formatNumber(localSorobanController.currentExercise.b), localSorobanController.TextManager.formatNumber(localSorobanController.currentExercise.expected))}</div>`;
            setControlButtonsVisibility(true);
        }
    }
}

function htLoadContent() {
    htWriteNavigation();

    localSorobanController.TextManager = {
        get: function(id) {
            const element = document.getElementById(id);
            return element ? element.innerHTML : id;
        },
    
        format: function(template, data) {
            let result = template;
            for (const [key, value] of Object.entries(data)) {
                let displayValue = value;
                if (typeof value === 'number' && isNaN(value)) displayValue = '0';
                if (displayValue === undefined || displayValue === null) displayValue = '';
                result = result.split("{" + key + "}").join(displayValue);
            }
            return result;
        },
    
        getStepPrefix: function() {
            return this.get('txt_stepPrefix');
        },
    
        getCorrectMessage: function() {
            return this.get('txt_correctMessage');
        },
    
        getPerfectMessage: function(a, b, result) {
            return this.format(this.get('txt_perfectMessage'), { a, b, result });
        },
    
        getCongratsMessage: function(a, b, result) {
            return this.format(this.get('txt_congratsMessage'), { a, b, result });
        },

        getFinalLevelMessage: function() {
            return this.get('txt_finalLevelMessage');
        },

        getStep1Instruction: function(a, columns) {
            return this.format(this.get('txt_step1Instruction'), { a, columns });
        },
    
        getSimpleAddInstruction: function(placeName, digit, result) {
            return this.format(this.get('txt_simpleAddInstruction'), { placeName, digit, result });
        },
    
        getCarryInstruction: function(placeName, digit, digitA, total, nextPlace, complement, result) {
            return this.format(this.get('txt_carryInstruction'), { 
                placeName, digit, digitA, digit, total, nextPlace, complement, result 
            });
        },
    
        getFinalInstruction: function(a, b, result) {
            return this.format(this.get('txt_finalInstruction'), { a, b, result });
        },
    
        getStepStatus: function(current, total) {
            return this.format(this.get('txt_stepStatus'), { current, total });
        },
    
        getReadyStatus: function() {
            return this.get('txt_readyStatus');
        },
    
        getWelcomeMessage: function() {
            return this.get('txt_welcomeMessage');
        },
    
        getUnitUnits: function() {
            return this.get('txt_units');
        },
    
        getUnitTens: function() {
            return this.get('txt_tens');
        },
    
        getUnitHundreds: function() {
            return this.get('txt_hundreds');
        },
    
        getUnitThousands: function() {
            return this.get('txt_thousands');
        },
    
        getUnitTenThousands: function() {
            return this.get('txt_tenthousands');
        },
    
        getUnitHundredThousands: function() {
            return this.get('txt_hundredthousands');
        },
    
        getUnitMillions: function() {
            return this.get('txt_million');
        },
    
        getUnitTenMillions: function() {
            return this.get('txt_tenmillions');
        },
    
        getUnitHundredMillions: function() {
            return this.get('txt_hundredmillions');
        },
    
        getNextText: function() {
            return this.get('txt_next');
        },

        formatNumber: function(num) {
            if (typeof num !== 'number' || isNaN(num)) return '0';
            const locale = $("#site_language").val();
            return new Intl.NumberFormat(locale).format(num);
        }
    };

    initAbacus();
    const _ = id => document.getElementById(id);
    _('nextStepBtn') && (_('nextStepBtn').onclick = nextStep);
    _('resetTutorBtn') && (_('resetTutorBtn').onclick = () => { startNewExercise(); });
    _('resetButton') && (_('resetButton').onclick = () => { resetTutorToStepOne(); });
    _('nextLevelBtn') && (_('nextLevelBtn').onclick = () => { toggleLevel(); });
    _('btnSorobanMode') && (_('btnSorobanMode').onclick = () => { htSorobanSwitchMode('soroban'); });
    _('btnSuanpanMode') && (_('btnSuanpanMode').onclick = () => { htSorobanSwitchMode('suanpan'); });
    _('btnSchyotyMode') && (_('btnSchyotyMode').onclick = () => { htSorobanSwitchMode('schyoty'); });
    _('btnCalculiMode') && (_('btnCalculiMode').onclick = () => { htSorobanSwitchMode('calculi'); });
    window.checkCurrentStepPositive = checkCurrentStepPositive;
    
    _('stepMessage') && (_('stepMessage').innerHTML = `${localSorobanController.TextManager.getStepPrefix()} ${localSorobanController.TextManager.getWelcomeMessage()}`);

    startNewExercise();

    window.htSorobanLoadContent = undefined;
    window.htTriangleLoadContent = undefined;
    window.htLoadExercise = undefined;
    return false;
}
