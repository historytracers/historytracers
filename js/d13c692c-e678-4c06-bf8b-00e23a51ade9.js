// SPDX-License-Identifier: GPL-3.0-or-later

// Playing with Sources: the levels of every family are stored in game_v2 (one
// level per entry). Each family has a pool of levels, and every game draws
// htSrcDrawd13c692c of them at random (or the number given in
// htSrcDrawFamilyd13c692c for that family). Their imageDesc holds the localized level as HTML, with
// the dates already converted to the calendar chosen by the reader:
//   .htSrcLevel[data-family][data-kind]
//                             > .htSrcLevelTitle, .htSrcFacts > li
//                             > .htSrcStep[data-answer] > .htSrcQuestion,
//                               .htSrcOptions > li > .htSrcOption, .htSrcWhy
var htSrcLevelsd13c692c = {};
var htSrcGamed13c692c = [];
var htSrcDrawd13c692c = 5;
// Families with many contradictions draw more levels in each game.
var htSrcDrawFamilyd13c692c = {"bef0d876-1105-4eb7-902c-72129d0baeb0": 10};
var htSrcFamilyd13c692c = null;
var htSrcLeveld13c692c = 0;
var htSrcStepd13c692c = 0;
var htSrcScored13c692c = 0;
var htSrcTotald13c692c = 0;
var htSrcFirstTryd13c692c = true;
// Position of the right answer for every question of the current game.
var htSrcPositionsd13c692c = {};

function htSrcParseLevels() {
    htSrcLevelsd13c692c = {};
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

        if (!(family in htSrcLevelsd13c692c)) {
            htSrcLevelsd13c692c[family] = [];
        }
        htSrcLevelsd13c692c[family].push({
            "kind": level.attr("data-kind"),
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
var htSrcMinKindsd13c692c = {"primary": 1, "book": 2, "validate": 2, "wish": 2};

// Draws the levels of one game: first the minimum of every kind, then the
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
    for (var kind in htSrcMinKindsd13c692c) {
        if (kind in kinds) {
            pick(kinds[kind], htSrcMinKindsd13c692c[kind]);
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

function htSrcShowStep() {
    var levels = htSrcGamed13c692c;
    var level = levels[htSrcLeveld13c692c];
    var step = level.steps[htSrcStepd13c692c];

    $("#htSrcProgress").text(htSrcMessage("#htSrcLevelMsg", {"LEVEL": htSrcLeveld13c692c + 1, "TOTAL": levels.length}) + " - " +
                             htSrcMessage("#htSrcQuestionMsg", {"QUESTION": htSrcStepd13c692c + 1, "TOTAL": level.steps.length}));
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
    var key = htSrcLeveld13c692c + "_" + htSrcStepd13c692c;
    var position = (key in htSrcPositionsd13c692c) ? htSrcPositionsd13c692c[key] : -1;
    var order = htSrcOptionOrder(step, position);
    for (var j = 0; j < order.length; j++) {
        var btn = $("<button type=\"button\" class=\"orderGameBtn htSrcAnswerBtn\"></button>");
        btn.attr("data-option", order[j]);
        btn.html(step.options[order[j]].text);
        answers.append(btn);
    }
    htSrcFirstTryd13c692c = true;
    // The button that brought the reader here (a family, Play again or Next)
    // is hidden now, so hand keyboard focus to the new question.
    htSrcFocus("#htSrcQuestion");
}

// Moves keyboard focus to an element that is not focusable by default, so
// keyboard and screen-reader users keep their place when the button they used
// disappears.
function htSrcFocus(id) {
    $(id).attr("tabindex", "-1").trigger("focus");
}

function htSrcCheckAnswer(btn) {
    var level = htSrcGamed13c692c[htSrcLeveld13c692c];
    var step = level.steps[htSrcStepd13c692c];
    var option = parseInt(btn.attr("data-option"), 10);
    var feedback = $("#htSrcFeedback");

    // #htSrcFeedback is a status region: show it before changing its text, so
    // screen readers announce the explanation.
    feedback.show().html(step.options[option].why);
    if (option == step.answer) {
        if (htSrcFirstTryd13c692c) {
            htSrcScored13c692c++;
        }
        btn.addClass("orderGameBtnMatched");
        $(".htSrcAnswerBtn").prop("disabled", true);
        feedback.removeClass("htSrcFeedbackWrong").addClass("htSrcFeedbackRight");
        $("#htSrcNext").show().trigger("focus");
    } else {
        htSrcFirstTryd13c692c = false;
        btn.addClass("htSrcAnswerWrong").prop("disabled", true);
        feedback.removeClass("htSrcFeedbackRight").addClass("htSrcFeedbackWrong");
    }
}

function htSrcNext() {
    var levels = htSrcGamed13c692c;
    htSrcStepd13c692c++;
    if (htSrcStepd13c692c >= levels[htSrcLeveld13c692c].steps.length) {
        htSrcStepd13c692c = 0;
        htSrcLeveld13c692c++;
    }

    if (htSrcLeveld13c692c >= levels.length) {
        $("#htSrcBoard").hide();
        $("#htSrcScore").text(htSrcMessage("#htSrcScoreMsg", {"SCORE": htSrcScored13c692c, "TOTAL": htSrcTotald13c692c}));
        $("#htSrcEnd").show();
        htSrcFocus("#htSrcEnd .htSrcCongrats");
        return;
    }
    htSrcShowStep();
}

function htSrcStart(family) {
    if (!(family in htSrcLevelsd13c692c)) {
        return;
    }
    htSrcFamilyd13c692c = family;
    htSrcLeveld13c692c = 0;
    htSrcStepd13c692c = 0;
    htSrcScored13c692c = 0;
    htSrcTotald13c692c = 0;
    var total = (family in htSrcDrawFamilyd13c692c) ? htSrcDrawFamilyd13c692c[family] : htSrcDrawd13c692c;
    htSrcGamed13c692c = htSrcDrawLevels(htSrcLevelsd13c692c[family], total);
    var levels = htSrcGamed13c692c;
    htSrcPositionsd13c692c = htSrcDrawPositions(levels);
    for (var i = 0; i < levels.length; i++) {
        htSrcTotald13c692c += levels[i].steps.length;
    }

    $("#htSrcFamilies").hide();
    $("#htSrcEnd").hide();
    $("#htSrcBoard").show();
    htSrcShowStep();
}

function htLoadContent() {
    htWriteNavigation();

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
        htSrcStart(htSrcFamilyd13c692c);
        return false;
    });

    return false;
}
