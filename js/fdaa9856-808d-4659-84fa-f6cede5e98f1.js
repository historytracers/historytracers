// SPDX-License-Identifier: GPL-3.0-or-later

var localAnswerVectorfdaa9856 = undefined;

function htLoadExercise() {
    if (localAnswerVectorfdaa9856 == undefined) {
        localAnswerVectorfdaa9856 = htLoadAnswersFromExercise();
    } else {
        htResetAnswers(localAnswerVectorfdaa9856);
    }
}

function htLoadContent() {
    htWriteNavigation();

    htSetImageSrc("imgB", "images/BritishMuseum/mid_00404485_001.jpg");
    htSetImageSrc("imgCMP", "images/Mapswire/mapswire-world-political-white-equal_earth_babylon.png");
    htSetImageSrc("imgCradle", "images/Mapswire/mapswire-world-political-white-equal_earth_cradle.png");

    return false;
}

function htCheckAnswers()
{
    if (localAnswerVectorfdaa9856 != undefined) {
        for (let i = 0; i < localAnswerVectorfdaa9856.length; i++) {
            htCheckExerciseAnswer("exercise"+i, localAnswerVectorfdaa9856[i], "#answer"+i, "#explanation"+i);
        }
    }
}
