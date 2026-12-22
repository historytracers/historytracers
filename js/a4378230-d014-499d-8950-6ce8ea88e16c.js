// SPDX-License-Identifier: GPL-3.0-or-later

// Adding two numbers chosen by the user with Soroban, Suanpan (算盤),
// Schyoty (счёты) and Calculi. The abacus board is the shared one (js/ht_abacus.js).
// This is the chosen-numbers variation of 61455ac4-1672-417a-bd25-4068ade2f05a:
// the user types two whole numbers between 0 and 9999999 instead of having
// the app draw them. He then does the addition alone, or clicks "Help me?"
// to be taught the same addition step by step, as in the earlier practice
// (f91d9720-3085-4e71-ae5d-7e7cf6b7b7b2) and in the chosen-numbers writing
// game (b58877fe-400b-470d-b65e-36f46e8c3032).
//
// The decimal point (⚫) always stays at the rightmost column: the column
// where it sits is the units, and the columns to its left are the other
// integer orders. In Schyoty mode row r counts 10^r; in Calculi mode the nine
// columns run from hundred millions (10^8) to units (10^0), with no marker.

var localChosenAdditionController = {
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

var HT_CHOSEN_ADDITION_BADGE_COLORS = ["#ffb347", "#4caf50", "#ff7043", "#9c27b0", "#e91e63", "#00bcd4", "#ff9800", "#f44336", "#3f51b5"];

// Place-name keys by power of ten (10^p).
var HT_CHOSEN_ADDITION_INT_PLACE_KEYS = ["units", "tens", "hundreds", "thousands", "tenthousands", "hundredthousands", "million", "tenmillions", "hundredmillions"];
var HT_CHOSEN_ADDITION_LEVEL_COUNT = 9;
var HT_CHOSEN_ADDITION_MIN = 0;
var HT_CHOSEN_ADDITION_MAX = 9999999;
var HT_CHOSEN_ADDITION_MIN_TEXT = "0";
var HT_CHOSEN_ADDITION_MAX_TEXT = "9999999";

function htChosenAdditionStartMarkerCol() {
    return localSorobanController.COLUMNS - 1;
}

function htChosenAdditionIsSchyoty() {
    return localSorobanController.abacusMode === 'schyoty';
}

function htChosenAdditionIsCalculi() {
    return localSorobanController.abacusMode === 'calculi';
}

function htChosenAdditionCurrentValue() {
    if (htChosenAdditionIsSchyoty()) return htSchyotyGetNumericValue();
    if (htChosenAdditionIsCalculi()) return htCalculiGetNumericValue();
    return htSorobanGetCurrentNumericValue();
}

// Digits of a value in the nine columns, from the most significant column to
// the units column (the decimal point column).
function htChosenAdditionColumnsForValue(value) {
    const columns = htChosenAdditionIsCalculi() ? HT_CALCULI_COLUMNS : localSorobanController.COLUMNS;
    const digits = [];
    for (let i = 0; i < columns; i++) {
        const power = columns - 1 - i;
        digits.push(Math.floor(value / Math.pow(10, power)) % 10);
    }
    return digits;
}

// Digits of a value in the Schyoty rows: row r holds the digit of 10^r.
function htChosenAdditionSchyotyDigitsForValue(value) {
    const digits = [];
    for (let r = 0; r < HT_SCHYOTY_ROWS; r++) {
        digits.push(Math.floor(value / Math.pow(10, r)) % 10);
    }
    return digits;
}

function htChosenAdditionColumnState() {
    return htChosenAdditionIsCalculi() ? localSorobanController.calculiState : localSorobanController.state;
}

function htChosenAdditionColumnDigitsRaw() {
    const state = htChosenAdditionColumnState();
    const digits = [];
    const columns = htChosenAdditionIsCalculi() ? HT_CALCULI_COLUMNS : localSorobanController.COLUMNS;
    for (let i = 0; i < columns; i++) {
        const col = state[i];
        if (!col) return [];
        digits.push((col.upper * 5) + col.lower);
    }
    return digits;
}

function htChosenAdditionColumnDigitsDisplay() {
    return htChosenAdditionColumnDigitsRaw().map(function(value) { return value > 9 ? 9 : value; });
}

function htChosenAdditionBoardDigitsMatch(value) {
    if (htChosenAdditionIsSchyoty()) {
        const target = htChosenAdditionSchyotyDigitsForValue(value);
        if (!localSorobanController.schyotyState || localSorobanController.schyotyState.length !== target.length) return false;
        for (let r = 0; r < target.length; r++) {
            if (localSorobanController.schyotyState[r] !== target[r]) return false;
        }
        return true;
    }
    const target = htChosenAdditionColumnsForValue(value);
    const digits = htChosenAdditionColumnDigitsRaw();
    if (digits.length !== target.length) return false;
    for (let i = 0; i < target.length; i++) {
        if (digits[i] !== target[i]) return false;
    }
    return true;
}

function htChosenAdditionBoardMarkerMatches() {
    if (htChosenAdditionIsSchyoty() || htChosenAdditionIsCalculi()) return true;
    return localSorobanController.decimalMarkerCol === htChosenAdditionStartMarkerCol();
}

function htChosenAdditionMatchesValue(value) {
    return htChosenAdditionBoardMarkerMatches() && htChosenAdditionBoardDigitsMatch(value);
}

function htChosenAdditionUpdateDisplay() {
    const numSpan = document.getElementById('numericValue');
    if (numSpan) {
        if (htChosenAdditionIsSchyoty()) {
            numSpan.innerText = htSchyotyGetNumericValue().toString();
        } else if (htChosenAdditionIsCalculi()) {
            numSpan.innerText = htCalculiGetNumericValue().toString();
        } else if (localSorobanController.state && localSorobanController.state.length > 0) {
            const digits = htChosenAdditionColumnDigitsDisplay();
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
    htChosenAdditionOnBoardChange();
}

function htChosenAdditionClearAbacus() {
    if (htChosenAdditionIsSchyoty()) {
        htSchyotyInitState();
    } else if (htChosenAdditionIsCalculi()) {
        htCalculiInitState();
        htCalculiComputeLayout();
    } else {
        for (let i = 0; i < localSorobanController.COLUMNS; i++) {
            localSorobanController.state[i].upper = 0;
            localSorobanController.state[i].lower = 0;
        }
    }
    localSorobanController.decimalMarkerCol = htChosenAdditionStartMarkerCol();
    localSorobanController.isDraggingDecimal = false;
    if (typeof htSorobanRender === 'function') htSorobanRender();
    htChosenAdditionUpdateDisplay();
}

// The two numbers are typed by the user. Each must be a whole number in the
// allowed range and use only digits.
function htChosenAdditionParseNumbers(rawA, rawB) {
    const textA = String(rawA === undefined || rawA === null ? '' : rawA).trim();
    const textB = String(rawB === undefined || rawB === null ? '' : rawB).trim();
    if (!/^\d+$/.test(textA) || !/^\d+$/.test(textB)) return { "error": "txt_invalidFormat" };
    const a = Number(textA);
    const b = Number(textB);
    if (!(a >= HT_CHOSEN_ADDITION_MIN && a <= HT_CHOSEN_ADDITION_MAX)) return { "error": "txt_invalidRange" };
    if (!(b >= HT_CHOSEN_ADDITION_MIN && b <= HT_CHOSEN_ADDITION_MAX)) return { "error": "txt_invalidRange" };
    return { "a": a, "b": b };
}

function htChosenAdditionShowError(errorId) {
    const el = document.getElementById('chooseError');
    if (!el) return;
    const TM = localChosenAdditionController.TextManager;
    if (!TM) return;
    el.innerHTML = TM.format(TM.get(errorId), {
        "min": HT_CHOSEN_ADDITION_MIN_TEXT,
        "max": HT_CHOSEN_ADDITION_MAX_TEXT
    });
}

function htChosenAdditionReadNumbers() {
    const first = document.getElementById('firstNumberInput');
    const second = document.getElementById('secondNumberInput');
    const parsed = htChosenAdditionParseNumbers(first ? first.value : '', second ? second.value : '');
    const error = document.getElementById('chooseError');
    if (parsed.error) {
        htChosenAdditionShowError(parsed.error);
        return null;
    }
    if (error) error.innerHTML = '';
    return parsed;
}

// Step-by-step teaching of a + b, as in the previous practice. The number of
// columns follows the chosen numbers (and their sum, which may need one more
// column than either addend).
function htChosenAdditionBuildSteps(a, b) {
    const TM = localChosenAdditionController.TextManager;
    const maxDigits = Math.max(1, String(a).length, String(b).length, String(a + b).length);
    const placeNames = [];
    const multipliers = [];
    for (let p = 0; p < maxDigits; p++) {
        placeNames.push(TM.getPlace(HT_CHOSEN_ADDITION_INT_PLACE_KEYS[p]));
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

function htChosenAdditionUpdateLevelBadge() {
    const label = localChosenAdditionController.TextManager.get('txt_lvl' + localChosenAdditionController.levelIdx);
    const color = HT_CHOSEN_ADDITION_BADGE_COLORS[localChosenAdditionController.levelIdx];
    ['levelBadge', 'setupLevelBadge'].forEach(function(id) {
        const badge = document.getElementById(id);
        if (badge) {
            badge.innerHTML = label;
            badge.style.background = color;
        }
    });
}

function htChosenAdditionSetStepVisibility(show) {
    const nextStepBtn = document.getElementById('nextStepBtn');
    if (!nextStepBtn) return;
    if (show) nextStepBtn.classList.remove('hidden');
    else nextStepBtn.classList.add('hidden');
}

// "Help me?" is offered while the chosen addition is waiting to be done. It
// stays available for the whole unsolved challenge and is only hidden when
// guided help starts or the challenge succeeds.
function htChosenAdditionSetHelpVisibility(show) {
    const helpBtn = document.getElementById('gameHelpBtn');
    if (!helpBtn) return;
    if (show) helpBtn.classList.remove('hidden');
    else helpBtn.classList.add('hidden');
}

// The numbers are chosen on their own screen: the abacus is only revealed
// once two valid numbers have been submitted.
function htChosenAdditionShowSetup() {
    const setup = document.getElementById('chooserSetup');
    const game = document.getElementById('chooserGame');
    if (setup) setup.classList.remove('htChooserHidden');
    if (game) game.classList.add('htChooserHidden');
}

function htChosenAdditionShowGame() {
    const setup = document.getElementById('chooserSetup');
    const game = document.getElementById('chooserGame');
    if (setup) setup.classList.add('htChooserHidden');
    if (game) game.classList.remove('htChooserHidden');
    // The canvas uses its width attribute for layout, but recomputing keeps
    // the mouse hit regions accurate after the container becomes visible.
    if (typeof htSorobanComputeLayout === 'function') htSorobanComputeLayout();
    if (typeof htSorobanRender === 'function') htSorobanRender();
}

// Congratulations are shown once, in the feedback area below the tutor panel.
function htChosenAdditionShowCongrats(html) {
    const feedback = document.getElementById('feedbackArea');
    if (feedback) feedback.innerHTML = '<div class="congrats">' + html + '</div>';
    const message = document.getElementById('stepMessage');
    if (message) message.innerHTML = '';
}

function htChosenAdditionShowProblem() {
    const TM = localChosenAdditionController.TextManager;
    const ctl = localChosenAdditionController;
    const display = document.getElementById('problemDisplay');
    if (display) display.innerHTML = TM.formatNumber(ctl.a) + ' + ' + TM.formatNumber(ctl.b);
}

function htChosenAdditionShowChallengePrompt() {
    const TM = localChosenAdditionController.TextManager;
    const message = document.getElementById('stepMessage');
    const status = document.getElementById('stepStatus');
    if (message) message.innerHTML = TM.get('txt_challengeMessage');
    if (status) status.innerHTML = TM.get('txt_challengeStatus');
}

function htChosenAdditionClearCongrats() {
    const feedback = document.getElementById('feedbackArea');
    if (feedback) feedback.innerHTML = '';
    htChosenAdditionShowChallengePrompt();
}

function htChosenAdditionMarkLevelCompleted() {
    const ctl = localChosenAdditionController;
    if (ctl.levelIdx >= 0 && ctl.levelIdx < ctl.completedLevels.length) {
        ctl.completedLevels[ctl.levelIdx] = true;
    }
}

function htChosenAdditionStartChallenge() {
    const ctl = localChosenAdditionController;
    if (!localSorobanController.canvas || !ctl.TextManager) return;
    const numbers = htChosenAdditionReadNumbers();
    if (!numbers) return;
    htChosenAdditionShowGame();
    ctl.a = numbers.a;
    ctl.b = numbers.b;
    ctl.expected = numbers.a + numbers.b;
    ctl.active = true;
    ctl.helpMode = false;
    ctl.solved = false;
    ctl.finalLevelShown = false;
    // Set up the step state before clearing the board: clearing triggers a
    // board-change check, which must not see steps left over from a previous
    // exercise.
    ctl.steps = htChosenAdditionBuildSteps(ctl.a, ctl.b);
    ctl.currentStepIdx = 0;
    ctl.stepCompleted = false;
    htChosenAdditionShowProblem();
    htChosenAdditionShowChallengePrompt();
    const feedback = document.getElementById('feedbackArea');
    if (feedback) feedback.innerHTML = '';
    htChosenAdditionUpdateLevelBadge();
    htChosenAdditionSetStepVisibility(false);
    htChosenAdditionSetHelpVisibility(true);
    // Clear the board last: clearing triggers the board-change check, so the
    // challenge UI must already be in place. This also shows congratulations
    // immediately when both chosen numbers are 0.
    htChosenAdditionClearAbacus();
}

function htChosenAdditionCheckChallenge() {
    const ctl = localChosenAdditionController;
    if (!ctl.active || ctl.helpMode) return;
    if (!htChosenAdditionMatchesValue(ctl.expected)) {
        if (ctl.finalLevelShown) {
            ctl.finalLevelShown = false;
            const feedback = document.getElementById('feedbackArea');
            if (feedback) feedback.innerHTML = '';
        }
        if (ctl.solved) {
            ctl.solved = false;
            htChosenAdditionClearCongrats();
            htChosenAdditionSetHelpVisibility(true);
        }
        return;
    }
    if (ctl.solved) return;
    ctl.solved = true;
    htChosenAdditionMarkLevelCompleted();
    const TM = ctl.TextManager;
    htChosenAdditionShowCongrats(TM.getCongratsMessage(TM.formatNumber(ctl.a), TM.formatNumber(ctl.b), TM.formatNumber(ctl.expected)));
    htChosenAdditionSetStepVisibility(false);
    htChosenAdditionSetHelpVisibility(false);
}

function htChosenAdditionStartHelp() {
    const ctl = localChosenAdditionController;
    if (!localSorobanController.canvas || !ctl.TextManager) return;
    // The setup screen reads the two inputs; the game panel reuses the
    // numbers already chosen.
    let numbers = null;
    if (ctl.active) {
        numbers = { "a": ctl.a, "b": ctl.b };
    } else {
        numbers = htChosenAdditionReadNumbers();
    }
    if (!numbers) return;
    htChosenAdditionShowGame();
    ctl.a = numbers.a;
    ctl.b = numbers.b;
    ctl.expected = numbers.a + numbers.b;
    ctl.active = true;
    ctl.helpMode = true;
    ctl.solved = false;
    ctl.finalLevelShown = false;
    ctl.stepCompleted = false;
    htChosenAdditionSetHelpVisibility(false);
    // Set up the step state before clearing the board: clearing triggers a
    // board-change check, which must not see steps left over from a previous
    // exercise.
    ctl.steps = htChosenAdditionBuildSteps(ctl.a, ctl.b);
    ctl.currentStepIdx = 0;
    ctl.stepCompleted = false;
    htChosenAdditionClearAbacus();
    htChosenAdditionShowProblem();
    const TM = ctl.TextManager;
    const message = document.getElementById('stepMessage');
    const status = document.getElementById('stepStatus');
    const feedback = document.getElementById('feedbackArea');
    if (message) message.innerHTML = TM.get('txt_helpIntro') + ' ' + ctl.steps[0].instruction;
    if (status) status.innerHTML = TM.getStepStatus(1, ctl.steps.length);
    if (feedback) feedback.innerHTML = '';
    htChosenAdditionSetStepVisibility(true);
}

function htChosenAdditionShowRestoreMarker() {
    if (htChosenAdditionIsSchyoty() || htChosenAdditionIsCalculi()) return;
    const TM = localChosenAdditionController.TextManager;
    const feedback = document.getElementById('feedbackArea');
    if (feedback) {
        feedback.innerHTML = '<div class="warning-message"><span class="warning-icon">⚠</span><span>' +
            TM.format(TM.get('txt_restoreMarker'), { "column": htChosenAdditionStartMarkerCol() + 1 }) + '</span></div>';
    }
}

function htChosenAdditionFinishHelp() {
    const ctl = localChosenAdditionController;
    ctl.helpMode = false;
    ctl.solved = true;
    ctl.stepCompleted = false;
    htChosenAdditionMarkLevelCompleted();
    const TM = ctl.TextManager;
    htChosenAdditionShowCongrats(TM.getHelpDoneMessage(TM.formatNumber(ctl.a), TM.formatNumber(ctl.b), TM.formatNumber(ctl.expected)));
    htChosenAdditionSetStepVisibility(false);
}

function htChosenAdditionNextStep() {
    const ctl = localChosenAdditionController;
    if (!ctl.helpMode || !ctl.steps.length || ctl.currentStepIdx >= ctl.steps.length) return;
    const step = ctl.steps[ctl.currentStepIdx];
    if (!htChosenAdditionMatchesValue(step.targetValue)) {
        if (!htChosenAdditionBoardMarkerMatches() && htChosenAdditionBoardDigitsMatch(step.targetValue)) {
            htChosenAdditionShowRestoreMarker();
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
        setTimeout(function() { if (window.checkCurrentChosenAdditionStepPositive) window.checkCurrentChosenAdditionStepPositive(); }, 50);
    } else {
        htChosenAdditionFinishHelp();
    }
}

function htChosenAdditionNewNumbers() {
    const ctl = localChosenAdditionController;
    if (!localSorobanController.canvas || !ctl.TextManager) return;
    const TM = ctl.TextManager;
    ctl.helpMode = false;
    ctl.solved = false;
    ctl.active = false;
    ctl.finalLevelShown = false;
    ctl.a = 0;
    ctl.b = 0;
    ctl.expected = 0;
    ctl.steps = [];
    ctl.currentStepIdx = 0;
    ctl.stepCompleted = false;
    const first = document.getElementById('firstNumberInput');
    const second = document.getElementById('secondNumberInput');
    if (first) first.value = '';
    if (second) second.value = '';
    const error = document.getElementById('chooseError');
    if (error) error.innerHTML = '';
    const setupMessage = document.getElementById('setupMessage');
    if (setupMessage) setupMessage.innerHTML = TM.get('txt_setupMessage');
    const display = document.getElementById('problemDisplay');
    if (display) display.innerHTML = TM.get('txt_challengeStatus') + ' -- + --';
    htChosenAdditionShowChallengePrompt();
    const feedback = document.getElementById('feedbackArea');
    if (feedback) feedback.innerHTML = '';
    localSorobanController.decimalMarkerCol = htChosenAdditionStartMarkerCol();
    htChosenAdditionClearAbacus();
    htChosenAdditionUpdateLevelBadge();
    htChosenAdditionSetStepVisibility(false);
    htChosenAdditionSetHelpVisibility(false);
    htChosenAdditionShowSetup();
    if (first) first.focus();
}

function htChosenAdditionNextLevel() {
    const ctl = localChosenAdditionController;
    ctl.levelIdx++;
    let wrapped = false;
    if (ctl.levelIdx >= HT_CHOSEN_ADDITION_LEVEL_COUNT) {
        ctl.levelIdx = 0;
        wrapped = true;
    }
    const allLevelsCompleted = ctl.completedLevels.every(Boolean);
    htChosenAdditionNewNumbers();
    if (wrapped && allLevelsCompleted) {
        const setupMessage = document.getElementById('setupMessage');
        if (setupMessage) setupMessage.innerHTML = '<div class="congrats">' + ctl.TextManager.get('txt_finalLevelMessage') + '</div>';
    }
}

function htChosenAdditionOnBoardChange() {
    if (localChosenAdditionController.helpMode) {
        if (window.checkCurrentChosenAdditionStepPositive) window.checkCurrentChosenAdditionStepPositive();
    } else {
        htChosenAdditionCheckChallenge();
    }
}

window.checkCurrentChosenAdditionStepPositive = function() {
    const ctl = localChosenAdditionController;
    if (!ctl.helpMode || !ctl.steps.length || ctl.currentStepIdx >= ctl.steps.length) return;
    const step = ctl.steps[ctl.currentStepIdx];
    const feedback = document.getElementById('feedbackArea');
    if (!htChosenAdditionMatchesValue(step.targetValue)) {
        ctl.stepCompleted = false;
        if (!htChosenAdditionBoardMarkerMatches() && htChosenAdditionBoardDigitsMatch(step.targetValue)) {
            htChosenAdditionShowRestoreMarker();
        } else if (feedback && feedback.innerHTML && !feedback.innerHTML.includes('congrats')) {
            feedback.innerHTML = '';
        }
        return;
    }
    if (ctl.stepCompleted) return;
    ctl.stepCompleted = true;
    const TM = ctl.TextManager;
    if (ctl.currentStepIdx === ctl.steps.length - 1) {
        htChosenAdditionFinishHelp();
    } else if (feedback) {
        feedback.innerHTML = '<div class="success-message">' + TM.getCorrectMessage() + '</div>';
    }
};

function htLoadContent() {
    htWriteNavigation();

    localChosenAdditionController.TextManager = {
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

    htSorobanUpdateDisplay = htChosenAdditionUpdateDisplay;

    const htChosenAdditionOrigToggleUpper = htSorobanToggleUpper;
    htSorobanToggleUpper = function(col, beadIdx) {
        htChosenAdditionOrigToggleUpper(col, beadIdx);
        htChosenAdditionOnBoardChange();
    };
    const htChosenAdditionOrigHandleLowerClick = htSorobanHandleLowerClick;
    htSorobanHandleLowerClick = function(col, beadIdx) {
        htChosenAdditionOrigHandleLowerClick(col, beadIdx);
        htChosenAdditionOnBoardChange();
    };
    const htChosenAdditionOrigMoveDecimalMarker = htSorobanMoveDecimalMarkerToColumn;
    htSorobanMoveDecimalMarkerToColumn = function(targetCol) {
        htChosenAdditionOrigMoveDecimalMarker(targetCol);
        htChosenAdditionOnBoardChange();
    };

    // Switching between Soroban, Suanpan, Schyoty and Calculi keeps the value
    // already set on the board, as in the previous practice, instead of clearing it.
    const htChosenAdditionOrigSwitchMode = htSorobanSwitchMode;
    htSorobanSwitchMode = function(mode) {
        if (localSorobanController.abacusMode === mode) return;
        const ctl = localChosenAdditionController;
        const wasSolved = ctl.active && !ctl.helpMode && ctl.solved;
        const currentValue = htChosenAdditionCurrentValue();
        htChosenAdditionOrigSwitchMode(mode);
        localSorobanController.decimalMarkerCol = htChosenAdditionStartMarkerCol();
        htSetAbacusValue(currentValue);
        htChosenAdditionOnBoardChange();
        if (wasSolved && ctl.active && !ctl.helpMode && ctl.solved && htChosenAdditionMatchesValue(ctl.expected)) {
            const TM = ctl.TextManager;
            htChosenAdditionShowCongrats(TM.getCongratsMessage(TM.formatNumber(ctl.a), TM.formatNumber(ctl.b), TM.formatNumber(ctl.expected)));
            htChosenAdditionSetStepVisibility(false);
            htChosenAdditionSetHelpVisibility(false);
        }
    };

    // "⟳ Reset abacus" keeps the chosen addition: it only clears the board
    // and, in help mode, rewinds the step sequence.
    htSorobanResetSoroban = function() {
        if (localSorobanController._multTimer) {
            clearInterval(localSorobanController._multTimer);
            localSorobanController._multTimer = null;
        }
        const ctl = localChosenAdditionController;
        if (!ctl.active) return;
        localSorobanController.decimalMarkerCol = htChosenAdditionStartMarkerCol();
        htChosenAdditionClearAbacus();
        const TM = ctl.TextManager;
        const message = document.getElementById('stepMessage');
        const status = document.getElementById('stepStatus');
        const feedback = document.getElementById('feedbackArea');
        if (ctl.helpMode) {
            ctl.currentStepIdx = 0;
            ctl.stepCompleted = false;
            if (message) message.innerHTML = TM.get('txt_helpIntro') + ' ' + ctl.steps[0].instruction;
            if (status) status.innerHTML = TM.getStepStatus(1, ctl.steps.length);
            htChosenAdditionSetStepVisibility(true);
        } else {
            ctl.solved = false;
            htChosenAdditionShowChallengePrompt();
            htChosenAdditionSetStepVisibility(false);
            htChosenAdditionSetHelpVisibility(true);
        }
        if (feedback) feedback.innerHTML = '';
        setTimeout(function() { htChosenAdditionOnBoardChange(); }, 0);
    };

    // --- Buttons ---

    const _ = id => document.getElementById(id);
    _('calculateBtn') && (_('calculateBtn').onclick = function() { htChosenAdditionStartChallenge(); });
    _('setupHelpBtn') && (_('setupHelpBtn').onclick = function() { htChosenAdditionStartHelp(); });
    _('gameHelpBtn') && (_('gameHelpBtn').onclick = function() { htChosenAdditionStartHelp(); });
    _('resetTutorBtn') && (_('resetTutorBtn').onclick = function() { htChosenAdditionNewNumbers(); });
    _('nextLevelBtn') && (_('nextLevelBtn').onclick = function() { htChosenAdditionNextLevel(); });
    _('nextStepBtn') && (_('nextStepBtn').onclick = function() { htChosenAdditionNextStep(); });
    const enterToCalculate = function(e) {
        if (e.key === 'Enter') {
            e.preventDefault();
            htChosenAdditionStartChallenge();
        }
    };
    _('firstNumberInput') && (_('firstNumberInput').onkeydown = enterToCalculate);
    _('secondNumberInput') && (_('secondNumberInput').onkeydown = enterToCalculate);

    // htSorobanLoadContent() runs after this function in the script loader, so
    // the chooser is only set up after the board has been initialized.
    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', function() {
            setTimeout(htChosenAdditionNewNumbers, 0);
        });
    } else {
        setTimeout(htChosenAdditionNewNumbers, 0);
    }

    return false;
}
