// SPDX-License-Identifier: GPL-3.0-or-later

// Adding alone with Soroban, Suanpan (算盤), Schyoty (счёты) and Calculi.
// The abacus board is the shared one (js/ht_abacus.js). Unlike the previous
// practice (f91d9720-3085-4e71-ae5d-7e7cf6b7b7b2), no step instructions are
// shown at first: the two numbers to add are drawn at random for the current
// level and the user sets the result on the abacus by himself. If he cannot
// do it alone, "Help me?" must teach the same addition step by step, in the
// style of that previous practice and of the chosen-numbers game
// (b58877fe-400b-470d-b65e-36f46e8c3032).
//
// The decimal point (⚫) always stays at the rightmost column: the column
// where it sits is the units, and the columns to its left are the other
// integer orders. In Schyoty mode row r counts 10^r; in Calculi mode the nine
// columns run from hundred millions (10^8) to units (10^0), with no marker.

var localAdditionAloneController = {
    "levelIdx": 0,
    "a": 0,
    "b": 0,
    "expected": 0,
    "active": false,
    "steps": [],
    "currentStepIdx": 0,
    "stepCompleted": false,
    "helpMode": false,
    "solved": false,
    "finalLevelShown": false,
    "completedLevels": [false, false, false, false, false, false, false, false, false],
    "TextManager": null
};

var HT_ADDITION_ALONE_BADGE_COLORS = ["#ffb347", "#4caf50", "#ff7043", "#9c27b0", "#e91e63", "#00bcd4", "#ff9800", "#f44336", "#3f51b5"];

// Place-name keys by power of ten (10^p).
var HT_ADDITION_ALONE_INT_PLACE_KEYS = ["units", "tens", "hundreds", "thousands", "tenthousands", "hundredthousands", "million", "tenmillions", "hundredmillions"];
var HT_ADDITION_ALONE_LEVEL_COUNT = 9;

function htAdditionAloneStartMarkerCol() {
    return localSorobanController.COLUMNS - 1;
}

function htAdditionAloneIsSchyoty() {
    return localSorobanController.abacusMode === 'schyoty';
}

function htAdditionAloneIsCalculi() {
    return localSorobanController.abacusMode === 'calculi';
}

function htAdditionAloneCurrentValue() {
    if (htAdditionAloneIsSchyoty()) return htSchyotyGetNumericValue();
    if (htAdditionAloneIsCalculi()) return htCalculiGetNumericValue();
    return htSorobanGetCurrentNumericValue();
}

// Digits of a value in the nine columns, from the most significant column to
// the units column (the decimal point column).
function htAdditionAloneColumnsForValue(value) {
    const columns = htAdditionAloneIsCalculi() ? HT_CALCULI_COLUMNS : localSorobanController.COLUMNS;
    const digits = [];
    for (let i = 0; i < columns; i++) {
        const power = columns - 1 - i;
        digits.push(Math.floor(value / Math.pow(10, power)) % 10);
    }
    return digits;
}

// Digits of a value in the Schyoty rows: row r holds the digit of 10^r.
function htAdditionAloneSchyotyDigitsForValue(value) {
    const digits = [];
    for (let r = 0; r < HT_SCHYOTY_ROWS; r++) {
        digits.push(Math.floor(value / Math.pow(10, r)) % 10);
    }
    return digits;
}

function htAdditionAloneColumnState() {
    return htAdditionAloneIsCalculi() ? localSorobanController.calculiState : localSorobanController.state;
}

function htAdditionAloneColumnDigitsRaw() {
    const state = htAdditionAloneColumnState();
    const digits = [];
    const columns = htAdditionAloneIsCalculi() ? HT_CALCULI_COLUMNS : localSorobanController.COLUMNS;
    for (let i = 0; i < columns; i++) {
        const col = state[i];
        if (!col) return [];
        digits.push((col.upper * 5) + col.lower);
    }
    return digits;
}

function htAdditionAloneColumnDigitsDisplay() {
    return htAdditionAloneColumnDigitsRaw().map(function(value) { return value > 9 ? 9 : value; });
}

function htAdditionAloneBoardDigitsMatch(value) {
    if (htAdditionAloneIsSchyoty()) {
        const target = htAdditionAloneSchyotyDigitsForValue(value);
        if (!localSorobanController.schyotyState || localSorobanController.schyotyState.length !== target.length) return false;
        for (let r = 0; r < target.length; r++) {
            if (localSorobanController.schyotyState[r] !== target[r]) return false;
        }
        return true;
    }
    const target = htAdditionAloneColumnsForValue(value);
    const digits = htAdditionAloneColumnDigitsRaw();
    if (digits.length !== target.length) return false;
    for (let i = 0; i < target.length; i++) {
        if (digits[i] !== target[i]) return false;
    }
    return true;
}

function htAdditionAloneBoardMarkerMatches() {
    if (htAdditionAloneIsSchyoty() || htAdditionAloneIsCalculi()) return true;
    return localSorobanController.decimalMarkerCol === htAdditionAloneStartMarkerCol();
}

function htAdditionAloneMatchesValue(value) {
    return htAdditionAloneBoardMarkerMatches() && htAdditionAloneBoardDigitsMatch(value);
}

function htAdditionAloneUpdateDisplay() {
    const numSpan = document.getElementById('numericValue');
    if (numSpan) {
        if (htAdditionAloneIsSchyoty()) {
            numSpan.innerText = htSchyotyGetNumericValue().toString();
        } else if (htAdditionAloneIsCalculi()) {
            numSpan.innerText = htCalculiGetNumericValue().toString();
        } else if (localSorobanController.state && localSorobanController.state.length > 0) {
            const digits = htAdditionAloneColumnDigitsDisplay();
            const markerCol = localSorobanController.decimalMarkerCol;
            let intStr = digits.slice(0, markerCol + 1).join('');
            intStr = intStr.replace(/^0+/, '');
            if (intStr === '') intStr = '0';
            numSpan.innerText = intStr;
        }
    }
    if (typeof htSorobanCheckOverflow === 'function') htSorobanCheckOverflow();
    // Every board interaction funnels through the display update. Checking
    // here as well as in the event wrappers guarantees that reaching the sum
    // (or the current help step) is always noticed, whichever way the beads
    // were moved (mouse, touch or keyboard).
    htAdditionAloneOnBoardChange();
}

function htAdditionAloneClearAbacus() {
    if (htAdditionAloneIsSchyoty()) {
        htSchyotyInitState();
    } else if (htAdditionAloneIsCalculi()) {
        htCalculiInitState();
        htCalculiComputeLayout();
    } else {
        for (let i = 0; i < localSorobanController.COLUMNS; i++) {
            localSorobanController.state[i].upper = 0;
            localSorobanController.state[i].lower = 0;
        }
    }
    localSorobanController.decimalMarkerCol = htAdditionAloneStartMarkerCol();
    localSorobanController.isDraggingDecimal = false;
    if (typeof htSorobanRender === 'function') htSorobanRender();
    htAdditionAloneUpdateDisplay();
}

// Random numbers for the current level, as in the previous practice.
function htAdditionAloneGenerateNumbers() {
    const levelIdx = localAdditionAloneController.levelIdx;
    if (levelIdx === 0) {
        return { "a": Math.floor(Math.random() * 10), "b": Math.floor(Math.random() * 10) };
    } else if (levelIdx === 1) {
        return { "a": Math.floor(Math.random() * 99) + 1, "b": Math.floor(Math.random() * 99) + 1 };
    } else if (levelIdx === 2) {
        return { "a": Math.floor(Math.random() * 900) + 100, "b": Math.floor(Math.random() * 900) + 100 };
    } else if (levelIdx === 3) {
        return { "a": Math.floor(Math.random() * 9000) + 1000, "b": Math.floor(Math.random() * 9000) + 1000 };
    } else if (levelIdx === 4) {
        return { "a": Math.floor(Math.random() * 10000) + 10000, "b": Math.floor(Math.random() * 10000) + 10000 };
    } else if (levelIdx === 5) {
        return { "a": Math.floor(Math.random() * 100000) + 100000, "b": Math.floor(Math.random() * 100000) + 100000 };
    } else if (levelIdx === 6) {
        return { "a": Math.floor(Math.random() * 1000000) + 1000000, "b": Math.floor(Math.random() * 1000000) + 1000000 };
    } else if (levelIdx === 7) {
        return { "a": Math.floor(Math.random() * 10000000) + 10000000, "b": Math.floor(Math.random() * 10000000) + 10000000 };
    } else {
        return { "a": Math.floor(Math.random() * 100000000) + 100000000, "b": Math.floor(Math.random() * 100000000) + 100000000 };
    }
}

// Step-by-step teaching of a + b, as in the previous practice: write the
// first number, then add each non-zero digit of the second number in its
// column, carrying 1 within the same step when the column reaches 10.
function htAdditionAloneBuildSteps(a, b) {
    const TM = localAdditionAloneController.TextManager;
    const maxDigits = localAdditionAloneController.levelIdx + 1;
    const placeNames = [];
    const multipliers = [];
    for (let p = 0; p < maxDigits; p++) {
        placeNames.push(TM.getPlace(HT_ADDITION_ALONE_INT_PLACE_KEYS[p]));
        multipliers.push(Math.pow(10, p));
    }

    const steps = [];
    const placeDescription = placeNames.slice().reverse().join(', ');
    const fmt = function(n) { return TM.formatNumber(n); };
    steps.push({
        "instruction": TM.getStep1Instruction(fmt(a), placeDescription),
        "targetValue": a
    });

    let currentValue = a;
    for (let p = 0; p < maxDigits; p++) {
        const digitB = Math.floor(b / multipliers[p]) % 10;
        if (digitB === 0) continue;

        const digitA = Math.floor(currentValue / multipliers[p]) % 10;
        const total = digitA + digitB;

        if (total < 10) {
            currentValue += digitB * multipliers[p];
            steps.push({
                "instruction": TM.getSimpleAddInstruction(placeNames[p], digitB, fmt(currentValue)),
                "targetValue": currentValue
            });
        } else {
            const complement = 10 - digitB;
            const newValue = currentValue + (multipliers[p] * 10) - (complement * multipliers[p]);
            const nextPlace = (p + 1 < placeNames.length) ? placeNames[p + 1] : TM.get('txt_next');
            steps.push({
                "instruction": TM.getCarryInstruction(placeNames[p], digitB, digitA, total, nextPlace, complement, fmt(newValue)),
                "targetValue": newValue
            });
            currentValue = newValue;
        }
    }

    steps.push({
        "instruction": TM.getFinalInstruction(fmt(a), fmt(b), fmt(a + b)),
        "targetValue": a + b
    });
    return steps;
}

function htAdditionAloneUpdateLevelBadge() {
    const label = localAdditionAloneController.TextManager.get('txt_lvl' + localAdditionAloneController.levelIdx);
    const color = HT_ADDITION_ALONE_BADGE_COLORS[localAdditionAloneController.levelIdx];
    const badge = document.getElementById('levelBadge');
    if (badge) {
        badge.innerHTML = label;
        badge.style.background = color;
    }
}

function htAdditionAloneSetStepVisibility(show) {
    const nextStepBtn = document.getElementById('nextStepBtn');
    if (!nextStepBtn) return;
    if (show) nextStepBtn.classList.remove('hidden');
    else nextStepBtn.classList.add('hidden');
}

// "Help me?" is offered while the addition is waiting to be done alone. It
// stays available for the whole unsolved challenge and is only hidden when
// guided help starts or the challenge succeeds.
function htAdditionAloneSetHelpVisibility(show) {
    const helpBtn = document.getElementById('gameHelpBtn');
    if (!helpBtn) return;
    if (show) helpBtn.classList.remove('hidden');
    else helpBtn.classList.add('hidden');
}

// Congratulations are shown once, in the feedback area below the tutor panel.
function htAdditionAloneShowCongrats(html) {
    const feedback = document.getElementById('feedbackArea');
    if (feedback) feedback.innerHTML = '<div class="congrats">' + html + '</div>';
    const message = document.getElementById('stepMessage');
    if (message) message.innerHTML = '';
}

function htAdditionAloneShowProblem() {
    const TM = localAdditionAloneController.TextManager;
    const ctl = localAdditionAloneController;
    const display = document.getElementById('problemDisplay');
    if (display) display.innerHTML = TM.formatNumber(ctl.a) + ' + ' + TM.formatNumber(ctl.b);
}

function htAdditionAloneShowChallengePrompt() {
    const TM = localAdditionAloneController.TextManager;
    const message = document.getElementById('stepMessage');
    const status = document.getElementById('stepStatus');
    if (message) message.innerHTML = TM.get('txt_challengeMessage');
    if (status) status.innerHTML = TM.get('txt_challengeStatus');
}

function htAdditionAloneClearCongrats() {
    const feedback = document.getElementById('feedbackArea');
    if (feedback) feedback.innerHTML = '';
    htAdditionAloneShowChallengePrompt();
}

function htAdditionAloneMarkLevelCompleted() {
    const ctl = localAdditionAloneController;
    if (ctl.levelIdx >= 0 && ctl.levelIdx < ctl.completedLevels.length) {
        ctl.completedLevels[ctl.levelIdx] = true;
    }
}

function htAdditionAloneStartNewExercise() {
    const ctl = localAdditionAloneController;
    if (!localSorobanController.canvas || !ctl.TextManager) return;
    ctl.helpMode = false;
    ctl.solved = false;
    ctl.finalLevelShown = false;
    ctl.stepCompleted = false;
    let nums = htAdditionAloneGenerateNumbers();
    // A sum of 0 would be solved by the empty board cleared below.
    while (nums.a + nums.b === 0) nums = htAdditionAloneGenerateNumbers();
    ctl.a = nums.a;
    ctl.b = nums.b;
    ctl.expected = nums.a + nums.b;
    ctl.active = true;
    // Set up the step state before clearing the board: clearing triggers a
    // board-change check, which must not see steps left over from a previous
    // exercise.
    ctl.steps = htAdditionAloneBuildSteps(ctl.a, ctl.b);
    ctl.currentStepIdx = 0;
    htAdditionAloneShowProblem();
    htAdditionAloneShowChallengePrompt();
    const feedback = document.getElementById('feedbackArea');
    if (feedback) feedback.innerHTML = '';
    htAdditionAloneUpdateLevelBadge();
    htAdditionAloneSetStepVisibility(false);
    htAdditionAloneSetHelpVisibility(true);
    // Clear the board last: clearing triggers the board-change check, so the
    // challenge UI must already be in place.
    htAdditionAloneClearAbacus();
}

function htAdditionAloneCheckChallenge() {
    const ctl = localAdditionAloneController;
    if (!ctl.active || ctl.helpMode) return;
    if (!htAdditionAloneMatchesValue(ctl.expected)) {
        if (ctl.finalLevelShown) {
            ctl.finalLevelShown = false;
            const feedback = document.getElementById('feedbackArea');
            if (feedback) feedback.innerHTML = '';
        }
        if (ctl.solved) {
            ctl.solved = false;
            htAdditionAloneClearCongrats();
            htAdditionAloneSetHelpVisibility(true);
        }
        return;
    }
    if (ctl.solved) return;
    ctl.solved = true;
    htAdditionAloneMarkLevelCompleted();
    const TM = ctl.TextManager;
    htAdditionAloneShowCongrats(TM.getCongratsMessage(TM.formatNumber(ctl.a), TM.formatNumber(ctl.b), TM.formatNumber(ctl.expected)));
    htAdditionAloneSetStepVisibility(false);
    htAdditionAloneSetHelpVisibility(false);
}

function htAdditionAloneStartHelp() {
    const ctl = localAdditionAloneController;
    if (!localSorobanController.canvas || !ctl.TextManager || !ctl.active) return;
    ctl.helpMode = true;
    ctl.solved = false;
    ctl.finalLevelShown = false;
    ctl.stepCompleted = false;
    htAdditionAloneSetHelpVisibility(false);
    ctl.steps = htAdditionAloneBuildSteps(ctl.a, ctl.b);
    ctl.currentStepIdx = 0;
    ctl.stepCompleted = false;
    // Clearing the board triggers a board-change check, so the step state
    // must already be in place.
    htAdditionAloneClearAbacus();
    htAdditionAloneShowProblem();
    const TM = ctl.TextManager;
    const message = document.getElementById('stepMessage');
    const status = document.getElementById('stepStatus');
    const feedback = document.getElementById('feedbackArea');
    if (message) message.innerHTML = TM.get('txt_helpIntro') + ' ' + ctl.steps[0].instruction;
    if (status) status.innerHTML = TM.getStepStatus(1, ctl.steps.length);
    if (feedback) feedback.innerHTML = '';
    htAdditionAloneSetStepVisibility(true);
}

function htAdditionAloneShowRestoreMarker() {
    if (htAdditionAloneIsSchyoty() || htAdditionAloneIsCalculi()) return;
    const TM = localAdditionAloneController.TextManager;
    const feedback = document.getElementById('feedbackArea');
    if (feedback) {
        feedback.innerHTML = '<div class="warning-message"><span class="warning-icon">⚠</span><span>' +
            TM.format(TM.get('txt_restoreMarker'), { "column": htAdditionAloneStartMarkerCol() + 1 }) + '</span></div>';
    }
}

function htAdditionAloneFinishHelp() {
    const ctl = localAdditionAloneController;
    ctl.helpMode = false;
    ctl.solved = true;
    ctl.stepCompleted = false;
    htAdditionAloneMarkLevelCompleted();
    const TM = ctl.TextManager;
    htAdditionAloneShowCongrats(TM.getHelpDoneMessage(TM.formatNumber(ctl.a), TM.formatNumber(ctl.b), TM.formatNumber(ctl.expected)));
    htAdditionAloneSetStepVisibility(false);
}

function htAdditionAloneNextStep() {
    const ctl = localAdditionAloneController;
    if (!ctl.helpMode || !ctl.steps.length || ctl.currentStepIdx >= ctl.steps.length) return;
    const step = ctl.steps[ctl.currentStepIdx];
    if (!htAdditionAloneMatchesValue(step.targetValue)) {
        if (!htAdditionAloneBoardMarkerMatches() && htAdditionAloneBoardDigitsMatch(step.targetValue)) {
            htAdditionAloneShowRestoreMarker();
        }
        return;
    }
    if (ctl.currentStepIdx + 1 < ctl.steps.length) {
        ctl.currentStepIdx++;
        ctl.stepCompleted = false;
        const TM = ctl.TextManager;
        const message = document.getElementById('stepMessage');
        const status = document.getElementById('stepStatus');
        const feedback = document.getElementById('feedbackArea');
        if (message) message.innerHTML = TM.getStepPrefix() + ' ' + ctl.steps[ctl.currentStepIdx].instruction;
        if (status) status.innerHTML = TM.getStepStatus(ctl.currentStepIdx + 1, ctl.steps.length);
        if (feedback) feedback.innerHTML = '';
        setTimeout(function() { if (window.checkCurrentAdditionAloneStepPositive) window.checkCurrentAdditionAloneStepPositive(); }, 50);
    } else {
        htAdditionAloneFinishHelp();
    }
}

function htAdditionAloneNextLevel() {
    const ctl = localAdditionAloneController;
    ctl.levelIdx++;
    let wrapped = false;
    if (ctl.levelIdx >= HT_ADDITION_ALONE_LEVEL_COUNT) {
        ctl.levelIdx = 0;
        wrapped = true;
    }
    const allLevelsCompleted = ctl.completedLevels.every(Boolean);
    htAdditionAloneStartNewExercise();
    if (wrapped && allLevelsCompleted) {
        const feedback = document.getElementById('feedbackArea');
        if (feedback) feedback.innerHTML = '<div class="congrats">' + ctl.TextManager.get('txt_finalLevelMessage') + '</div>';
        ctl.finalLevelShown = true;
    }
}

function htAdditionAloneOnBoardChange() {
    if (localAdditionAloneController.helpMode) {
        if (window.checkCurrentAdditionAloneStepPositive) window.checkCurrentAdditionAloneStepPositive();
    } else {
        htAdditionAloneCheckChallenge();
    }
}

window.checkCurrentAdditionAloneStepPositive = function() {
    const ctl = localAdditionAloneController;
    if (!ctl.helpMode || !ctl.steps.length || ctl.currentStepIdx >= ctl.steps.length) return;
    const step = ctl.steps[ctl.currentStepIdx];
    const feedback = document.getElementById('feedbackArea');
    if (!htAdditionAloneMatchesValue(step.targetValue)) {
        ctl.stepCompleted = false;
        if (!htAdditionAloneBoardMarkerMatches() && htAdditionAloneBoardDigitsMatch(step.targetValue)) {
            htAdditionAloneShowRestoreMarker();
        } else if (feedback && feedback.innerHTML && !feedback.innerHTML.includes('congrats')) {
            feedback.innerHTML = '';
        }
        return;
    }
    if (ctl.stepCompleted) return;
    ctl.stepCompleted = true;
    const TM = ctl.TextManager;
    if (ctl.currentStepIdx === ctl.steps.length - 1) {
        htAdditionAloneFinishHelp();
    } else if (feedback) {
        feedback.innerHTML = '<div class="success-message">' + TM.getCorrectMessage() + '</div>';
    }
};

function htLoadContent() {
    htWriteNavigation();

    localAdditionAloneController.TextManager = {
        "get": function(id) {
            const element = document.getElementById(id);
            return element ? element.innerHTML : id;
        },

        "format": function(template, data) {
            let result = template;
            for (const [key, value] of Object.entries(data)) {
                let displayValue = value;
                if (typeof value === 'number' && isNaN(value)) displayValue = '0';
                if (displayValue === undefined || displayValue === null) displayValue = '';
                result = result.split("{" + key + "}").join(displayValue);
            }
            return result;
        },

        "getStepPrefix": function() {
            return this.get('txt_stepPrefix');
        },

        "getCorrectMessage": function() {
            return this.get('txt_correctMessage');
        },

        "getCongratsMessage": function(a, b, result) {
            return this.format(this.get('txt_congratsMessage'), { "a": a, "b": b, "result": result });
        },

        "getHelpDoneMessage": function(a, b, result) {
            return this.format(this.get('txt_helpDoneMessage'), { "a": a, "b": b, "result": result });
        },

        "getStep1Instruction": function(a, columns) {
            return this.format(this.get('txt_step1Instruction'), { "a": a, "columns": columns });
        },

        "getSimpleAddInstruction": function(placeName, digit, result) {
            return this.format(this.get('txt_simpleAddInstruction'), { "placeName": placeName, "digit": digit, "result": result });
        },

        "getCarryInstruction": function(placeName, digit, digitA, total, nextPlace, complement, result) {
            return this.format(this.get('txt_carryInstruction'), {
                "placeName": placeName, "digit": digit, "digitA": digitA, "total": total,
                "nextPlace": nextPlace, "complement": complement, "result": result
            });
        },

        "getFinalInstruction": function(a, b, result) {
            return this.format(this.get('txt_finalInstruction'), { "a": a, "b": b, "result": result });
        },

        "getStepStatus": function(current, total) {
            return this.format(this.get('txt_stepStatus'), { "current": current, "total": total });
        },

        "getPlace": function(key) {
            return this.get('txt_' + key);
        },

        "formatNumber": function(num) {
            if (typeof num !== 'number' || isNaN(num)) return '0';
            const locale = $("#site_language").val();
            return new Intl.NumberFormat(locale).format(num);
        }
    };

    // --- Board adjustments over the shared abacus (ht_abacus.js) ---

    htSorobanUpdateDisplay = htAdditionAloneUpdateDisplay;

    const htAdditionAloneOrigToggleUpper = htSorobanToggleUpper;
    htSorobanToggleUpper = function(col, beadIdx) {
        htAdditionAloneOrigToggleUpper(col, beadIdx);
        htAdditionAloneOnBoardChange();
    };
    const htAdditionAloneOrigHandleLowerClick = htSorobanHandleLowerClick;
    htSorobanHandleLowerClick = function(col, beadIdx) {
        htAdditionAloneOrigHandleLowerClick(col, beadIdx);
        htAdditionAloneOnBoardChange();
    };
    const htAdditionAloneOrigMoveDecimalMarker = htSorobanMoveDecimalMarkerToColumn;
    htSorobanMoveDecimalMarkerToColumn = function(targetCol) {
        htAdditionAloneOrigMoveDecimalMarker(targetCol);
        htAdditionAloneOnBoardChange();
    };

    // Switching between Soroban, Suanpan, Schyoty and Calculi keeps the value
    // already set on the board, as in the previous practice, instead of clearing it.
    const htAdditionAloneOrigSwitchMode = htSorobanSwitchMode;
    htSorobanSwitchMode = function(mode) {
        const previousMode = localSorobanController.abacusMode;
        if (previousMode === mode) return;
        const currentValue = htAdditionAloneCurrentValue();
        htAdditionAloneOrigSwitchMode(mode);
        localSorobanController.decimalMarkerCol = htAdditionAloneStartMarkerCol();
        htSetAbacusValue(currentValue);
        htAdditionAloneOnBoardChange();
    };

    // "⟳ Reset abacus" keeps the same addition: it only clears the board
    // and, in help mode, rewinds the step sequence.
    htSorobanResetSoroban = function() {
        if (localSorobanController._multTimer) {
            clearInterval(localSorobanController._multTimer);
            localSorobanController._multTimer = null;
        }
        const ctl = localAdditionAloneController;
        if (!ctl.active) return;
        localSorobanController.decimalMarkerCol = htAdditionAloneStartMarkerCol();
        htAdditionAloneClearAbacus();
        const TM = ctl.TextManager;
        const message = document.getElementById('stepMessage');
        const status = document.getElementById('stepStatus');
        const feedback = document.getElementById('feedbackArea');
        if (ctl.helpMode) {
            ctl.currentStepIdx = 0;
            ctl.stepCompleted = false;
            if (message) message.innerHTML = TM.get('txt_helpIntro') + ' ' + ctl.steps[0].instruction;
            if (status) status.innerHTML = TM.getStepStatus(1, ctl.steps.length);
            htAdditionAloneSetStepVisibility(true);
        } else {
            ctl.solved = false;
            htAdditionAloneShowChallengePrompt();
            htAdditionAloneSetStepVisibility(false);
            htAdditionAloneSetHelpVisibility(true);
        }
        if (feedback) feedback.innerHTML = '';
        setTimeout(function() { htAdditionAloneOnBoardChange(); }, 0);
    };

    // --- Buttons ---

    const _ = id => document.getElementById(id);
    _('gameHelpBtn') && (_('gameHelpBtn').onclick = function() { htAdditionAloneStartHelp(); });
    _('resetTutorBtn') && (_('resetTutorBtn').onclick = function() { htAdditionAloneStartNewExercise(); });
    _('nextLevelBtn') && (_('nextLevelBtn').onclick = function() { htAdditionAloneNextLevel(); });
    _('nextStepBtn') && (_('nextStepBtn').onclick = function() { htAdditionAloneNextStep(); });

    // htSorobanLoadContent() runs after this function in the script loader, so
    // the first exercise is only drawn after the board has been initialized.
    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', function() {
            setTimeout(htAdditionAloneStartNewExercise, 0);
        });
    } else {
        setTimeout(htAdditionAloneStartNewExercise, 0);
    }

    return false;
}
