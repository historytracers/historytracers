// SPDX-License-Identifier: GPL-3.0-or-later

var htGameUseTranslationImages = [];
var localGameVector052e06b9 = [];
var localGameUseVector052e06b9 = [];

var gameVectorVowel052e06b9 = [null, false, false];
var textOnScreen = "";
// Y ignored in this example due compexity for initial texts
var vowels = [65, 69, 73, 79, 85];
var consonants = [ 66, 67, 68, 70, 71, 72, 74, 75, 76, 77, 78, 80, 81, 82, 83, 84, 86, 88, 90];
var combinations = [ "CH", "SH", "PR", "TR", "TH", "FL", "LH", "NH", "WH" ];
var doubleVowel = false;
var doubleConsonant = false;
var level052e06b9 = 0;
var idxOnScreen052e06b9 = 0;

function htTestVowel(value) {
    switch (value) {
        case 65:
        case 69:
        case 73:
        case 79:
        case 85:
            return true;
    }
    return false;
}

function htGetVowel(value, idx) {
    var intPrevious = parseInt(value);

    var selector = 0;
    if (value < 0) {
        selector = htGetRandomArbitrary(0, 4);
    } else {
        if (intPrevious < 70) {
            selector = htGetRandomArbitrary(2, 4);
        } else {
            selector = htGetRandomArbitrary(0, 1);
        }
    }

    gameVectorVowel052e06b9[idx] = true;
    var v =  vowels[selector];
    return String.fromCharCode(v);
}

function htGetConsonant(min, max, idx) {
    var vidx = htGetRandomArbitrary(min, max);

    gameVectorVowel052e06b9[idx] = false;
    var c =  consonants[vidx];
    return String.fromCharCode(c);
}

function htGetLetter(idx)
{
    var value = htGetRandomArbitrary(65, 90);
    var ch = String.fromCharCode(value);

    var isVowel = htTestVowel(value);
    gameVectorVowel052e06b9[idx] = isVowel;

    return ch;
}

function htThreeLetters()
{
    var local_lang = $("#site_language").val();

    gameVectorVowel052e06b9[0] = gameVectorVowel052e06b9[1] = false;
    gameVectorVowel052e06b9[2] = true;
    var idx = htGetRandomArbitrary(0, combinations.length - 1);

    return combinations[idx] + htGetVowel(-1, 2);
}

function htSetValues() {
    textOnScreen = "";
    var previousValue = gameVectorVowel052e06b9[0];

    if (level052e06b9 < 2) {
        textOnScreen += htGetLetter(0);
        if (previousValue == null) {
            return;
        }

        if (previousValue == false && gameVectorVowel052e06b9[0] == false) {
            textOnScreen = htGetVowel(-1, 0);
        } else if (previousValue == true && gameVectorVowel052e06b9[0] == true) {
            textOnScreen = htGetConsonant(0, consonants.length - 1, 0);
        }
    } else if (level052e06b9 < 4) {
        textOnScreen = htGetConsonant(0, 10, 0) + htGetVowel(-1, 1);
    } else if (level052e06b9 < 7) {
        textOnScreen = htGetConsonant(11, consonants.length - 1, 0) + htGetVowel(-1, 1);
    } else {
        textOnScreen = htThreeLetters();
    }
}

function htWriteValuesOnScreen()
{
    idxOnScreen052e06b9 = 0;
    $("#cvFeedback").hide().html("");
    $("#cvtop").html(textOnScreen);
}

function htSetAnswer() {
    var idx = Math.floor(htGetRandomArbitrary(0, localGameUseVector052e06b9.length -1));
    if (level052e06b9 < 9) { 
        var imgName = htGameUseTranslationImages[idx];
        var obj = localGameUseVector052e06b9[idx];
        $("#gameImage").html("<img class=\"imgGameSize\" id=\"imgCorrect\" onclick=\"htImageZoom('imgCorrect', '0%')\" src=\""+obj.imagePath+"\"/><br /><span class=\"desc\">"+obj.imageDesc+"</span>");

        htGameUseTranslationImages.splice(idx, 1);
        localGameUseVector052e06b9.splice(idx, 1);
    } else {
        $("#gameImage").html("<i class=\"fa-solid fa-medal\" style=\"font-size:240px;color:gold;\"></i>");
        idxOnScreen052e06b9 = 0;
        level052e06b9 = -1;
    }

    if (htGameUseTranslationImages.length == 0) {
        htGameUseTranslationImages = [].concat(localGameVector052e06b9);
        localGameUseVector052e06b9 = [].concat(localGameVector05e06b9);
    }
    $("#nextLevel").show();
    idxOnScreen052e06b9 = 0;
    level052e06b9++;
}

// Explains why the pressed button is wrong. The letter being classified and
// the two localized templates (with a %LETTER% placeholder) are taken from the
// page, so every language can explain the reason in its own words.
function htShowWrongSelectionMessage(selection) {
    var letters = $("#cvtop").text();
    var letter = letters.charAt(idxOnScreen052e06b9);
    var templateId = (selection === "C") ? "#cvWordWrongConsonant" : "#cvWordWrongVowel";
    var message = $(templateId).text().split("%LETTER%").join(letter);
    $("#cvFeedback").text(message).show();
}

// The user presses an explicit Consonant (C) or Vowel (V) button instead of
// toggling the letter with the arrow keys. A wrong selection shows an
// explanation; a correct one advances to the next letter of the syllable.
function htCheckAnswer(selection) {
    if ($("#nextLevel").is(":visible") || level052e06b9 > 9) {
        return false;
    }

    var expectedVowel = gameVectorVowel052e06b9[idxOnScreen052e06b9];
    if ((selection === "V" && expectedVowel !== true) ||
        (selection === "C" && expectedVowel !== false)) {
        htShowWrongSelectionMessage(selection);
        return false;
    }

    $("#cvFeedback").hide().html("");
    idxOnScreen052e06b9++;
    if (level052e06b9 > 1) {
        if (level052e06b9 < 7 && idxOnScreen052e06b9 < 2) {
            return false;
        } else if (level052e06b9 > 6 && idxOnScreen052e06b9 < 3) {
            return false;
        }
    }
    htSetAnswer();
    return false;
}

function htLoadContent() {
    $("#nextLevel").hide();
    htWriteNavigation();

    htSetValues();
    htWriteValuesOnScreen();

    $("#nextLevel").on("click", function() {
        htSetValues();
        htWriteValuesOnScreen();

        $("#nextLevel").hide();
        $("#gameImage").html("");
    });

    $("#selectConsonant").on("click", function() {
        return htCheckAnswer("C");
    });

    $("#selectVowel").on("click", function() {
        return htCheckAnswer("V");
    });

    localGameVector052e06b9 = htLoadGameData();
    htGameUseTranslationImages = [].concat(localGameVector052e06b9);
    localGameUseVector052e06b9 = [].concat(localGameVector052e06b9);

    var local_lang = $("#site_language").val();
    switch(local_lang) {
        case "es-ES":
            combinations.pop();
            combinations[6] = "ll";
        case "pt-BR":
            combinations.pop();
            break;
        default:
            break;
    }

    
    htSetImageSrc("imgPhoenician", "images/BritishMuseum/437857001.jpg")
    return false;
}
