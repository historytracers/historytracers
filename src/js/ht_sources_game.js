// SPDX-License-Identifier: GPL-3.0-or-later

// Playing with Sources, shared by the game page and by the family pages that
// have levels in game_v2. The levels of every family are stored in game_v2 (one
// level per entry). Each family has a pool of levels, and every game draws
// htSrcDraw of them at random (or the number given in
// htSrcDrawFamily for that family). Their imageDesc holds the localized level as HTML, with
// the dates already converted to the calendar chosen by the reader:
//   .htSrcLevel[data-family][data-kind][data-fixed]
//                             > .htSrcLevelTitle, .htSrcFacts > li
//                             > .htSrcStep[data-answer] > .htSrcQuestion,
//                               .htSrcOptions > li > .htSrcOption, .htSrcWhy
var htSrcLevels = {};
var htSrcGame = [];
var htSrcDraw = 5;
// Families with many contradictions draw more levels in each game. The Humans
// have five drawn levels, followed by five fixed levels that compare species.
var htSrcDrawFamily = {"bef0d876-1105-4eb7-902c-72129d0baeb0": 10,
                       "33c83383-b9b5-43ec-987d-68f027f342b2": 10};
var htSrcFamily = null;
var htSrcLevel = 0;
var htSrcStep = 0;
var htSrcScore = 0;
var htSrcTotal = 0;
var htSrcFirstTry = true;
// Position of the right answer for every question of the current game.
var htSrcPositions = {};

function htSrcParseLevels() {
    htSrcLevels = {};
    var data = htLoadGameData();
    for (var i = 0; i < data.length; i++) {
        var level = $("<div>").html(data[i].imageDesc).children(".htSrcLevel").first();
        if (level.length == 0) {
            continue;
        }

        var family = level.attr("data-family");
        var steps = [];
        level.children(".htSrcStep").each(function() {
            var options = [];
            $(this).find(".htSrcOptions > li").each(function() {
                options.push({
                    "text": $(this).children(".htSrcOption").html(),
                    "why": $(this).children(".htSrcWhy").html()
                });
            });
            steps.push({
                "question": $(this).children(".htSrcQuestion").html(),
                "answer": parseInt($(this).attr("data-answer"), 10),
                "options": options
            });
        });

        var facts = [];
        level.find(".htSrcFacts > li").each(function() {
            facts.push($(this).html());
        });

        if (!(family in htSrcLevels)) {
            htSrcLevels[family] = [];
        }
        htSrcLevels[family].push({
            "kind": level.attr("data-kind"),
            "fixed": level.attr("data-fixed") === "1",
            "title": level.children(".htSrcLevelTitle").html(),
            "facts": facts,
            "steps": steps
        });
    }
}

function htSrcMessage(id, values) {
    var text = $(id).text();
    for (var key in values) {
        text = text.split("%" + key + "%").join(values[key]);
    }
    return text;
}

// Fisher-Yates shuffle of the option indexes, so the correct answer is not
// always in the same place.
function htSrcShuffle(total) {
    var order = [];
    for (var i = 0; i < total; i++) {
        order.push(i);
    }
    for (var j = total - 1; j > 0; j--) {
        var k = Math.floor(Math.random() * (j + 1));
        var tmp = order[j];
        order[j] = order[k];
        order[k] = tmp;
    }
    return order;
}

// Chooses where the right answer is shown for every question of one game. The
// positions are drawn from balanced bags, so in one game the right answer is
// shown about the same number of times in each place, in random order.
function htSrcDrawPositions(levels) {
    var positions = {};
    var bags = {};
    for (var i = 0; i < levels.length; i++) {
        for (var j = 0; j < levels[i].steps.length; j++) {
            var total = levels[i].steps[j].options.length;
            if (!(total in bags) || bags[total].length == 0) {
                bags[total] = htSrcShuffle(total);
            }
            positions[i + "_" + j] = bags[total].pop();
        }
    }
    return positions;
}

// Returns the option indexes in the order they are shown: the wrong options are
// shuffled and the right one is put at the position drawn for the question.
function htSrcOptionOrder(step, position) {
    var wrong = [];
    var order = htSrcShuffle(step.options.length);
    for (var i = 0; i < order.length; i++) {
        if (order[i] != step.answer) {
            wrong.push(order[i]);
        }
    }
    if (position < 0 || position > wrong.length) {
        position = Math.floor(Math.random() * (wrong.length + 1));
    }
    wrong.splice(position, 0, step.answer);
    return wrong;
}

// Minimum number of levels of each kind in one game. "primary": two primary
// sources disagree; "book": a later book is compared with the primary sources;
// "validate": the reader decides whether a source is primary for a fact;
// "wish": the reader looks for the wishes of the author. A family only uses
// the kinds that exist in its pool.
var htSrcMinKinds = {"primary": 1, "book": 2, "validate": 2, "wish": 2};

// Draws the levels of one game: first the levels with data-fixed="1", which are
// in every game, then the minimum of every kind (the fixed levels count), and the
// other levels are drawn from the rest of the pool, until the game has total
// levels. The levels keep the order of the pool.
function htSrcDrawLevels(pool, total) {
    var kinds = {};
    for (var i = 0; i < pool.length; i++) {
        if (!(pool[i].kind in kinds)) {
            kinds[pool[i].kind] = [];
        }
        kinds[pool[i].kind].push(i);
    }

    var chosen = [];
    for (var f = 0; f < pool.length; f++) {
        if (pool[f].fixed) {
            chosen.push(f);
        }
    }
    var pick = function(list, total) {
        var order = htSrcShuffle(list.length);
        for (var j = 0; j < order.length && total > 0; j++) {
            var idx = list[order[j]];
            if (chosen.indexOf(idx) < 0) {
                chosen.push(idx);
                total--;
            }
        }
    };
    for (var kind in htSrcMinKinds) {
        if (kind in kinds) {
            var have = 0;
            for (var c = 0; c < chosen.length; c++) {
                if (pool[chosen[c]].kind == kind) {
                    have++;
                }
            }
            pick(kinds[kind], htSrcMinKinds[kind] - have);
        }
    }
    var all = [];
    for (var k = 0; k < pool.length; k++) {
        all.push(k);
    }
    pick(all, total - chosen.length);

    chosen.sort(function(a, b) { return a - b; });
    var levels = [];
    for (var m = 0; m < chosen.length; m++) {
        levels.push(pool[chosen[m]]);
    }
    return levels;
}

function htSrcShowStep(moveFocus) {
    var levels = htSrcGame;
    var level = levels[htSrcLevel];
    var step = level.steps[htSrcStep];

    $("#htSrcProgress").text(htSrcMessage("#htSrcLevelMsg", {"LEVEL": htSrcLevel + 1, "TOTAL": levels.length}) + " - " +
                             htSrcMessage("#htSrcQuestionMsg", {"QUESTION": htSrcStep + 1, "TOTAL": level.steps.length}));
    $("#htSrcLevelTitle").html(level.title);

    var facts = "";
    for (var i = 0; i < level.facts.length; i++) {
        facts += "<li>" + level.facts[i] + "</li>";
    }
    $("#htSrcFacts").html(facts);

    $("#htSrcQuestion").html(step.question);
    $("#htSrcFeedback").hide().removeClass("htSrcFeedbackRight htSrcFeedbackWrong").html("");
    $("#htSrcNext").hide();

    var answers = $("#htSrcAnswers");
    answers.html("");
    var key = htSrcLevel + "_" + htSrcStep;
    var position = (key in htSrcPositions) ? htSrcPositions[key] : -1;
    var order = htSrcOptionOrder(step, position);
    for (var j = 0; j < order.length; j++) {
        var btn = $("<button type=\"button\" class=\"orderGameBtn htSrcAnswerBtn\"></button>");
        btn.attr("data-option", order[j]);
        btn.html(step.options[order[j]].text);
        answers.append(btn);
    }
    htSrcFirstTry = true;
    // The button that brought the reader here (a family, Play again or Next)
    // is hidden now, so hand keyboard focus to the new question.
    if (moveFocus !== false) {
        htSrcFocus("#htSrcQuestion");
    }
}

// Moves keyboard focus to an element that is not focusable by default, so
// keyboard and screen-reader users keep their place when the button they used
// disappears.
function htSrcFocus(id) {
    $(id).attr("tabindex", "-1").trigger("focus");
}

function htSrcCheckAnswer(btn) {
    var level = htSrcGame[htSrcLevel];
    var step = level.steps[htSrcStep];
    var option = parseInt(btn.attr("data-option"), 10);
    var feedback = $("#htSrcFeedback");

    // #htSrcFeedback is a status region: show it before changing its text, so
    // screen readers announce the explanation.
    feedback.show().html(step.options[option].why);
    if (option == step.answer) {
        if (htSrcFirstTry) {
            htSrcScore++;
        }
        btn.addClass("orderGameBtnMatched");
        $(".htSrcAnswerBtn").prop("disabled", true);
        feedback.removeClass("htSrcFeedbackWrong").addClass("htSrcFeedbackRight");
        $("#htSrcNext").show().trigger("focus");
    } else {
        htSrcFirstTry = false;
        btn.addClass("htSrcAnswerWrong").prop("disabled", true);
        feedback.removeClass("htSrcFeedbackRight").addClass("htSrcFeedbackWrong");
    }
}

function htSrcNext() {
    var levels = htSrcGame;
    htSrcStep++;
    if (htSrcStep >= levels[htSrcLevel].steps.length) {
        htSrcStep = 0;
        htSrcLevel++;
    }

    if (htSrcLevel >= levels.length) {
        $("#htSrcBoard").hide();
        $("#htSrcScore").text(htSrcMessage("#htSrcScoreMsg", {"SCORE": htSrcScore, "TOTAL": htSrcTotal}));
        $("#htSrcEnd").show();
        htSrcFocus("#htSrcEnd .htSrcCongrats");
        return;
    }
    htSrcShowStep();
}

// moveFocus is false when the game starts together with the page, so the reader
// is not taken from the top of a family page to the board.
function htSrcStart(family, moveFocus) {
    if (!(family in htSrcLevels)) {
        return;
    }
    htSrcFamily = family;
    htSrcLevel = 0;
    htSrcStep = 0;
    htSrcScore = 0;
    htSrcTotal = 0;
    var total = (family in htSrcDrawFamily) ? htSrcDrawFamily[family] : htSrcDraw;
    htSrcGame = htSrcDrawLevels(htSrcLevels[family], total);
    var levels = htSrcGame;
    htSrcPositions = htSrcDrawPositions(levels);
    for (var i = 0; i < levels.length; i++) {
        htSrcTotal += levels[i].steps.length;
    }

    $("#htSrcFamilies").hide();
    $("#htSrcEnd").hide();
    $("#htSrcBoard").show();
    htSrcShowStep(moveFocus);
}

function htSrcInit() {
    htSrcParseLevels();

    $(".htSrcFamilyBtn").on("click", function() {
        htSrcStart($(this).attr("data-family"));
        return false;
    });

    $("#htSrcAnswers").on("click", ".htSrcAnswerBtn", function() {
        htSrcCheckAnswer($(this));
        return false;
    });

    $("#htSrcNext").on("click", function() {
        htSrcNext();
        return false;
    });

    // A new game for the same family draws a new set of levels.
    $("#htSrcPlayAgain").on("click", function() {
        htSrcStart(htSrcFamily);
        return false;
    });

    // A family page has only its own levels and no list of families to choose.
    if ($("#htSrcFamilies").length == 0) {
        for (var family in htSrcLevels) {
            htSrcStart(family, false);
            break;
        }
    }
}
