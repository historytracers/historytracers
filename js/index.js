// SPDX-License-Identifier: GPL-3.0-or-later

function htReloadCurrentPage()
{
    $('#sbFeed').html("");
    htResetAllIndexes();
    var lastLoaded = $("#html_loaded").val();
    if (lastLoaded.lenght == 0 ) {
        lastLoaded = 'main';
    }

    htLoadPage('index','json', '', true);
    htLoadPage('language','json', '', true);
    htLoadPage('calendars','json', '', true);
    htLoadPage('theme','json', '', true);
    htLoadPage('common_keywords','json', '', true);
    htLoadPage('math_keywords','json', '', true);
    htLoadPage(lastLoaded, 'html', '', true);
}

function htDetectLocalLanguage()
{
    var lang = navigator.language || navigator.userLanguage;
    if (lang == undefined || lang == null || lang.length == 0) {
        lang = "en-US";
    } else {
        var llang =  lang.substring(0, 2).toLowerCase();
        if (($("#site_language option[value='"+lang+"']").length > 0) == false) {
            if (llang == "pt") {
                lang = "pt-BR";
            } else if (llang == "es") {
                lang = "es-ES";
            } else {
                lang = "en-US";
            }
        }

        // address browsers that stores only lower case values.
        var country = lang.substring(3).toUpperCase();
        llang =  lang.substring(0, 2).toLowerCase();
        lang = llang+'-'+country;
    }
    return lang;
}

function htSetIndexLang(urlParams) {
    var lang = htDetectLocalLanguage();
    if (typeof htGetStoredLang === 'function') {
        var storedLang = htGetStoredLang();
        if (storedLang && $("#site_language option[value='"+storedLang+"']").length > 0) {
            lang = storedLang;
        }
    }
    if (urlParams.has('lang')) {
        var selLang = urlParams.get('lang');
        if ($("#site_language option[value='"+selLang+"']").length > 0) {
            lang = selLang;
        }
    }

    return lang;
}

function htSetIndexCal(urlParams) {
    var cal = "gregory";
    if (typeof htGetStoredCalendar === 'function') {
        var storedCal = htGetStoredCalendar();
        if (storedCal && $("#site_calendar option[value='"+storedCal+"']").length > 0) {
            cal = storedCal;
        }
    }
    if (urlParams.has('cal')) {
        var selCalendar = urlParams.get('cal');
        if ($("#site_calendar option[value='"+selCalendar+"']").length > 0) {
            cal = selCalendar;
        }
    }

    return cal;
}

function htSetIndexRecreio(urlParams) {
    var rec = "30";
    if (typeof htGetStoredRecreio === 'function') {
        var storedRec = htGetStoredRecreio();
        if (storedRec && $("#site_recreio option[value='"+storedRec+"']").length > 0) {
            rec = storedRec;
        }
    }
    if (urlParams.has('rec')) {
        var selRec = urlParams.get('rec');
        if ($("#site_recreio option[value='"+selRec+"']").length > 0) {
            rec = selRec;
        }
    }

    return rec;
}

function htSetIndexFont(urlParams) {
    var font = "default";
    if (urlParams.has('font')) {
        var selFont = urlParams.get('font');
        if ($("#site_font_size option[value='"+selFont+"']").length > 0) {
            font = selFont;
        }
    } else if (typeof htGetStoredFontSize === 'function') {
        font = htGetStoredFontSize();
    }

    return font;
}

function htParseIndexRequest() {
    var urlParams = new URLSearchParams(window.location.search);
    var lang = htSetIndexLang(urlParams);
    var cal = htSetIndexCal(urlParams);
    var font = htSetIndexFont(urlParams);
    var rec = htSetIndexRecreio(urlParams);

    if (urlParams.has('atlas_page')) {
        var selAtlas = urlParams.get('atlas_page');
        if (selAtlas.length < 10) {
            selAtlas = "09b6fade-c61b-4f3b-b6b0-1c413b8a2dc1";
        }
        $("#atlas").val(selAtlas);
    }

    if (typeof htApplySelectValue === 'function') {
        var langFallback = (typeof htResolveLangFallback === 'function') ? htResolveLangFallback() : 'en-US';
        var calFallback = (typeof htResolveCalendarFallback === 'function') ? htResolveCalendarFallback() : 'gregory';
        lang = htApplySelectValue('site_language', lang, langFallback) || lang;
        cal = htApplySelectValue('site_calendar', cal, calFallback) || cal;
        font = htApplySelectValue('site_font_size', font, 'default') || font;
        rec = htApplySelectValue('site_recreio', rec, '30') || rec;
    } else {
        $('#site_language').val(lang);
        $('#site_calendar').val(cal);
        $('#site_font_size').val(font);
        $('#site_recreio').val(rec);
    }
    if (typeof htApplyFontSize === 'function') {
        htApplyFontSize(font);
    }
    if (typeof htSyncFontButton === 'function') {
        htSyncFontButton();
    }
    if (typeof htFitCalendarSelect === 'function') {
        htFitCalendarSelect();
    }
    if (typeof htStoreTopPrefs === 'function') {
        htStoreTopPrefs();
    }

    htLoadPage('index','json', '', false);
    htLoadPage('language','json', '', false);
    htLoadPage('lang_list','json', '', false);
    // Keep a handle on the img_options request so page content is only
    // rendered once htLocalImgSrc has been initialized. Otherwise images
    // configured in a content script may fall back to the production URL,
    // breaking offline access.
    var imgOptionsLoad = htLoadPage('img_options','json', '', false);
    htLoadPage('calendars','json', '', false);
    htLoadPage('common_keywords','json', '', false);
    htLoadPage('math_keywords','json', '', false);
    htLoadPage('theme','json', '', false);

    $('#site_language').on('change', function() {
        if (typeof htStoreTopPrefs === 'function') {
            htStoreTopPrefs();
        }
        htReloadCurrentPage();
    });

    $('#site_calendar').on('change', function() {
        if (typeof htStoreTopPrefs === 'function') {
            htStoreTopPrefs();
        }
        htReloadCurrentPage();
    });

    var loadRequestedPage = function() {
        if (urlParams.has('page')) {
            var page = urlParams.get('page');
            switch(page) {
                case 'genealogical_map':
                    htLoadPage('historical_events','html', page, false);
                    break;
                case 'main':
                case 'acknowledgement':
                case 'partnership':
                case 'sources':
                case 'genealogical_faq':
                case 'genealogical_first_steps':
                    htLoadPage('class_content','html', page, false);
                    break;
                case 'license':
                case 'contact':
                case 'physics':
                case 'philosophy':
                case 'historical_events':
                case 'biology':
                case 'chemistry':
                case 'history':
                case 'families':
                case 'myths_believes':
                case 'first_steps_menu':
                case 'first_steps':
                case 'first_steps_volume2':
                case 'sun_tzu_chess':
                case 'shapes':
                case 'indigenous_who':
                case 'indigenous_time':
                case 'math_games':
                case 'online_games':
                case 'text_game':
                case 'historical_game':
                case 'board_game':
                case 'release':
                case 'texts':
                case 'words':
                case 'literature':
                case 'atlas':
                case 'gallery':
                case 'documentation':
                    htLoadPage(page, 'html', '', false);
                    break;
                case 'tree':
                case 'class_content':
                    if (urlParams.has('arg')) {
                        var larg = urlParams.get('arg');
                        var lperson = (urlParams.has('person_id')) ? urlParams.get('person_id'): "";
                        var finalArg = (lperson.length == 0) ? larg : larg+'&person_id='+lperson;
                        if (urlParams.has('level')) {
                            $("#ScientificGameLevel").val(urlParams.get('level'));
                        }
                        htLoadPage(page,'html', finalArg, false);
                    } else {
                        htLoadPage(page,'html', '', false);
                    }
                    break;
                default:
                    break;
            }
        } else {
            htLoadPage('class_content','html', 'main', false);
        }
    };

    if (imgOptionsLoad != null && typeof imgOptionsLoad.always === "function") {
        imgOptionsLoad.always(loadRequestedPage);
    } else {
        loadRequestedPage();
    }
}

