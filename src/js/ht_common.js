// SPDX-License-Identifier: GPL-3.0-or-later

// https://stackoverflow.com/questions/11182924/how-to-check-if-javascript-object-is-json
var stringConstructor = "HT".constructor;
var vectorConstructor = [].constructor;
var objectConstructor = ({}).constructor;
let keywords = [ ];
let mathKeywords = [ ];
var lastTreeLoaded = { "page" : null, "arg" : '' };

var personNameMap = new Map();
var htFamilyTreeData = htBuildFamilyTree([]);
var htFamilyTreePalette = [ "#257de0", "#e0601c", "#00a07f", "#c08300", "#e24d8b", "#1f8f2c", "#7d5ce6", "#d63a3b",
                            "#0090a8", "#a5682a", "#b04fd0", "#7a8a00", "#c04a78", "#4f9a5a", "#5b74c8", "#d0704f" ];
var htFamilyTreeSource = { page: "", families: [], complete: true };

var contentMap = new Map();

var primarySourceMap = new Map();
var refSourceMap = new Map();
var holyRefSourceMap = new Map();
var smSourceMap = new Map();

var genealogicalStats = {};

var smGame = [];
var smGameTimeoutID = 0;

var htAtlas = new Map();
var htAtlasIdx = new Map();

var loadedIdx = [];
var htIndexesOrder = [];
// Titles of the index pages already received from the server, keyed by index
// name (e.g. "physics" -> "Universe"). They are filled by htFillTopIdx() and
// preferred by htSelectIndexName() so the navigation table always shows the
// same name used by the index page itself instead of a static keyword.
var htIndexTitles = {};
var htCurrentPage = "";
var htCurrentArg = "";
var htAllowJsonLoad = false;
var htHistoryIdx = new Map();
var htLiteratureIdx = new Map();
var htWordsIdx = new Map();
var htFirstStepsIdx = new Map();
var htFirstStepsVolume2Idx = new Map();
var htSunTzuChessIdx = new Map();
var htShapesIdx = new Map();
var htMathGamesIdx = new Map();
var htTextGameIdx = new Map();
var htHistoricalGameIdx = new Map();
var htBoardGameIdx = new Map();
var htIndigenousWhoIdx = new Map();
var htMythsBelievesIdx = new Map();
var htHistoricalEventsIdx = new Map();
var htBiologyIdx = new Map();
var htChemicalIdx = new Map();
var htPhysicsIdx = new Map();
var htPhilosophyIdx = new Map();
var htFamilyIdx = new Map();
var htGalleryIdx = new Map();
var htDocumentationIdx = new Map();

var extLatexIdx = 0;

var htGameImages = [ "MachuPicchu/MachuPicchu.jpg", "Xunantunich/WitzXunantunich.jpg", "Teotihuacan/TeotihuacanGeneral.jpg", "Teotihuacan/TeotihuacanMountains.jpg", "Caral/CaralPiramideH1.jpg", "Cuzco/PachacutiCuzco.jpg", "CahalPech/CahalPechPyramid.jpg", "Caracol/CaracolWitz.jpg", "JoyaCeren/JoyaCeren.jpg", "SanAndres/SanAndresPyramid.jpg", "Tikal/NecropoleTikal.jpg", "Tula/CiudadTula.jpg", "PeruPucllana/Huaca.jpg", "MiPueblito/MiPueblito.jpg", "Copan/CopanAltarGenealogy0.jpg", "Copan/CopanAltarGenealogy1.jpg", "Copan/CopanAltarGenealogy2.jpg", "Copan/CopanAltarGenealogy3.jpg", "Copan/StelaACopan.jpg", "Copan/CopanWholeTextStelaAltar.png", "GuatemalaKaminaljuyu/Kaminaljuyu.jpg" ];
var htGameImagesLocation = [ "Machu Picchu, Perú", "Xunantunich, Belieze", "Teotihuacan, México", "Caral, Perú", "Cusco, Perú", "Cahal Pech, Belieze", "Caracol, Belieze", "Joya de Ceren, El Salvador", "San Andres, El Salvador", "Tikal, Guatemala", "Ciudad de Tula, México", "Huaca Puclana, Perú", "Mi Pueblito, Panamá", "Copan, Honduras", "Copan, Honduras", "Copan, Honduras", "Copan, Honduras", "Teotihuacan, México", "Copan, Honduras", "Copan, Honduras", "Kaminaljuyu, Guatemala" ];
let htGameImageList = [ ];

var htEditable = undefined;
var htLocalImgSrc = false;

const skinTones = [
  "#0C0704", "#140B06", "#1A0F08", "#1F130B", "#26170F",
  "#2E1C12", "#362115", "#3F2A1A", "#4A2A1A", "#4E2E1B",
  "#5C3B1E", "#6A3E1E", "#784421", "#7E4E2B", "#8D5524",
  "#A5672C", "#B36B3C", "#B97A56", "#C68642", "#D99A6C",
  "#D9A066", "#DEB887", "#E0AC69", "#EEC9A3", "#F4C2A1",
  "#F5D0A9", "#F8D5B0", "#FAD5C0", "#FCE5D5", "#FFE5D9"
];

function htEnableEdition(data) {
    if (htEditable) {
        $(".htEditor").each(function() {
            $(this).css('visibility', 'visible');
        });
    }
}

function htSetImageSrc(imgId, imgPath) {
    let fullPath = imgPath;
    if (!htLocalImgSrc) {
        fullPath = "https://www.historytracers.org/" + imgPath;
    }
    $("[id='" + imgId + "']").attr("src", fullPath);
}

function htSetBackgroundImageSrc(imgId, imgPath) {
    let fullPath = imgPath;
    if (!htLocalImgSrc) {
        fullPath = "https://www.historytracers.org/" + imgPath;
    }
    $("[id='" + imgId + "']").css("background-image", "url('" + fullPath + "')");
}

function htGetImgSrcPrefix() {
    return htLocalImgSrc ? "" : "https://www.historytracers.org/";
}

//
//    Navigation Section
//

function htScrollToID(id) {
    var $target = $(id);
    if ($target.length === 0) {
        return;
    }
    $('html, body').scrollTop($target.offset().top);
}

function htScrollTree(id)
{
    var destination = $(id).val();
    if (destination != undefined) {
        var $target = $(id);
        if ($target.length === 0) {
            return;
        }
        $('html, body').scrollTop($target.offset().top);
    }
}

function htImageZoom(id, translate) {
    var $element = $("#" + id);
    var isZoomed = $element.hasClass("zoomed");

    if (!isZoomed) {
        var scale = 1.5;
        if (window.innerWidth < 600) {
            scale = 1.1;
        } else if (window.innerWidth < 768) {
            scale = 1.2;
        } else if (window.innerWidth < 992) {
            scale = 1.3;
        } else if (window.innerWidth < 1200) {
            scale = 1.3;
        }
        $element.css("transform", "scale(" + scale + ") translate(" + translate + ")");
    } else {
        $element.css("transform", "scale(1) translate(0, 0)");
    }

    $element.toggleClass("zoomed");
}

//
//    Reset Section
//

function htCleanSources()
{
    $("#tree-source").html("");
    $("#tree-ref").html("");
    $("#tree-holy-ref").html("");
    $("#tree-sm-ref").html("");
}

function htResetGenealogicalStats() {
    return { "primary_src" : 0, "reference_src" : 0, "holy_src": 0, "social_media_src": 0, "families": 0, "people": 0, "marriages": 0, "children": 0,
             "real_people": 0, "hypothetical_people": 0, "real_relationships": 0, "hypothetical_relationships": 0 };
}

function htResetAllIndexes()
{
    loadedIdx = [];
    htPendingIndexes = [];
    htIndexesOrder = [];
    // Index titles are language dependent, so they must be dropped together
    // with the index maps when the page (or the language) is reloaded.
    htIndexTitles = {};
    htCurrentPage = "";
    htCurrentArg = "";
    htAllowJsonLoad = false;

    // A retry loop from a previous page may still be running; stop it so a
    // fresh navigation is not re-rendered by stale state.
    if (htNavigationRetry != null) {
        clearInterval(htNavigationRetry);
        htNavigationRetry = null;
    }
    const indexMaps = [
        htHistoryIdx,
        htLiteratureIdx,
        htWordsIdx,
        htFirstStepsIdx,
        htFirstStepsVolume2Idx,
        htSunTzuChessIdx,
        htShapesIdx,
        htMathGamesIdx,
        htTextGameIdx,
        htHistoricalGameIdx,
        htBoardGameIdx,
        htFamilyIdx,
        htIndigenousWhoIdx,
        htMythsBelievesIdx,
        htHistoricalEventsIdx,
        htBiologyIdx,
        htChemicalIdx,
        htPhysicsIdx,
        htPhilosophyIdx,
        htAtlasIdx,
        htGalleryIdx,
        htDocumentationIdx
    ];

    indexMaps.forEach(map => {
        if (map && typeof map.clear === 'function') {
            map.clear();
        }
    });
}

function htResetAnswers(vector)
{
    if (!Array.isArray(vector)) {
        return;
    }

    const exerciseCount = vector.length;

    for (let i = 0; i < exerciseCount; i++) {
        const exerciseId = i;

        $(`#answer${exerciseId}`).text('');
        $(`input[name="exercise${exerciseId}"]`).prop('checked', false);

        $(`#explanation${exerciseId}`).css({
            display: 'none',
            visibility: 'hidden'
        });
    }
}

//
//    Reflection Section
//

function htAddTreeReflection(elementId, keywordIndex)
{
    const $element = $(elementId);

    if ($element.length === 0 || !Array.isArray(keywords)) {
        return;
    }

    if (keywordIndex >= 0 && keywordIndex < keywords.length) {
        $element.html(keywords[keywordIndex]);
    }
}

function htAddReligionReflection(elementSelector)
{
    const RELIGION_KEYWORD_INDEX = 69;
    if (!elementSelector || typeof elementSelector !== 'string') {
        return;
    }

    const $element = $(elementSelector);

    if ($element.length === 0 || !Array.isArray(keywords)) {
        return;
    } else if (keywords.length <= RELIGION_KEYWORD_INDEX) {
        return;
    }

    try {
        $element.html(keywords[RELIGION_KEYWORD_INDEX]);
    } catch (error) {
        console.error('Failed to set reflection content:', error);
    }
}

function htAddPaperDivs(generalID, id, text, before, later, i)
{
    var div = before + "<div id=\"paper-";
    div += (id != undefined) ? id : i;
    div += "\">";

    div += text;

    div += "</div>" + later;
    $(generalID).append(div);
}

//
//    Print Section
//

function htFillSourceContentToPrint(text, map, id)
{
    if (map.size == 0 || text.size == 0) {
        return text;
    }

    var mention = "";
    map.forEach((value, key) => {
        var textDate = "";
        if (value.date != undefined && value.date != null && value.date.length > 0) {
            var dateVector = value.date.split("-");
            textDate = htFillHTDate(dateVector);
        } else if (value.date_time != undefined && value.date_time != null && value.date_time.length > 0) {
            var dateVector = value.date_time.split("-");
            textDate = htFillHTDate(dateVector);
        }
        var urlValue = (value.url != undefined && value.url != null && value.url.length > 0) ? keywords[23]+"  "+value.url : "";
        var dateValue = ". [ "+keywords[22]+" "+textDate+" ].";
        mention += "<p>"+value.citation+" "+dateValue +" "+urlValue+"</p>";
    });

    const replacement = `<div id="${id}" class="cited-text">${mention}</div>`;
    return text.replace(`<div id="${id}" class="cited-text"></div>`, replacement);
}

function htFixImagesForPrint(html){
    const tmp=document.createElement('div');
    tmp.innerHTML=html;
    // Keep QR code in print with correct size (same as screen: 10% for #htPixQRCode, 25% for #htPixSideQRCode), remove other right-side bar content
    tmp.querySelectorAll('.top-bar-right, #top-bar-right, [class*="top-bar-right"]').forEach(el=>{
        const qrSide = el.querySelector('#htPixSideQRCode');
        if(qrSide){
            // Keep only QR code, remove other children of top-bar-right
            Array.from(el.children).forEach(child=>{
                if(child !== qrSide && !child.contains(qrSide) && !child.querySelector('#htPixSideQRCode')){
                    child.remove();
                }
            });
            // Ensure QR code image has correct size as on screen (25%)
            const qrImg = qrSide.querySelector('img');
            if(qrImg){ qrImg.setAttribute('width','25%'); qrImg.style.width='25%'; qrImg.style.maxWidth='25%'; qrImg.style.height='auto'; }
        } else {
            el.remove();
        }
    });
    // Ensure main content QR code (#htPixQRCode) also has correct size (10% as on screen)
    tmp.querySelectorAll('#htPixQRCode img').forEach(img=>{
        img.setAttribute('width','10%'); img.style.width='10%'; img.style.maxWidth='10%'; img.style.height='auto';
    });
    tmp.querySelectorAll('img').forEach(img=>{
        let src=img.getAttribute('src')||'';
        let isViewerHidden=false;
        if(src && !src.startsWith('http') && !src.startsWith('data:') && !src.startsWith('blob:')){
            let base=window.location.origin+'/';
            if(src.startsWith('/')) src=window.location.origin+src;
            else src=base+src.replace(/^\//,'');
            img.setAttribute('src',src);
        } else if(src && src.startsWith('https://www.historytracers.org/') && window.htLocalImgSrc){
            img.setAttribute('src', src.replace('https://www.historytracers.org/', window.location.origin+'/'));
            isViewerHidden=true;
        }
        if(isViewerHidden){
            img.setAttribute('data-ht-viewer-hidden','1');
            if(img.style.visibility==='hidden') img.style.visibility='visible';
            if(img.style.display==='none' && !img.hasAttribute('hidden')) img.style.display='';
        }
    });
    return tmp.innerHTML;
}
function htBuildPrintDocument(header, body, sources, headerStyle){
    function escapeHtmlAttr(s){ return String(s).replace(/&/g,'&amp;').replace(/"/g,'&quot;').replace(/'/g,'&#39;').replace(/</g,'&lt;').replace(/>/g,'&gt;'); }
    let fh=htFixImagesForPrint(header);
    let fb=htFixImagesForPrint(body);
    let fs=htFixImagesForPrint(sources);
    let printBoardPage = fb.indexOf('htBoardSheet') >= 0 ? '@page { size: A4 landscape; margin: 10mm; }' : '';
    let headerHtml = headerStyle ? `<div class="print-header" style="${escapeHtmlAttr(headerStyle)}text-align:center;margin-bottom:20px;">${fh}</div>` : `<h1>${fh}</h1>`;
    return `<!DOCTYPE html>
<html>
<head>
    <title>Print Document</title>
    <meta charset="UTF-8">
    <base href="${window.location.origin}/">
    <link rel="stylesheet" href="${window.location.origin}/css/ht_common.css">
    <link rel="stylesheet" href="${window.location.origin}/css/ht_math.css">
    <link rel="stylesheet" href="${window.location.origin}/css/fa_6_5_2.min.css">
    <style>
        ${printBoardPage}
        body {
            font-family: Arial, sans-serif;
            line-height: 1.6;
            margin: 20px;
        }
        ${printBoardPage ? 'body { font-size: 11pt; line-height: 1.4; }' : ''}
        .print-header {
            text-align: center;
            margin-bottom: 20px;
        }
        h1 {
            text-align: center;
            margin-bottom: 20px;
        }
        .cited-text {
            margin-top: 30px;
            border-top: 1px solid #ccc;
            padding-top: 15px;
        }
        /* Keep QR code visible in print with same size as screen (10% for #htPixQRCode, 25% for #htPixSideQRCode) */
        #htPixQRCode, #htPixSideQRCode { display:block !important; visibility:visible !important; text-align:center; }
        #htPixQRCode img { width:10% !important; max-width:10% !important; height:auto !important; }
        #htPixSideQRCode img { width:25% !important; max-width:25% !important; height:auto !important; }
        /* Hide other right-side bar content (date, latest link) but keep QR */
        .top-bar-right > *:not(#htPixSideQRCode):not(:has(#htPixSideQRCode)),
        #top-bar-right > *:not(#htPixSideQRCode) {
            display:none !important;
        }
        /* Ensure FontAwesome social symbols are visible in print */
        i[class*="fa-"], span[class*="fa-"], i.fa-brands, i.fa-solid, span.fa-brands {
            visibility: visible !important;
            display: inline-block !important;
            font-style: normal !important;
            -webkit-print-color-adjust: exact !important;
            print-color-adjust: exact !important;
        }
        img {
            height: auto;
            max-width: 100%;
            break-inside: avoid;
        }
        img[data-ht-viewer-hidden] {
            visibility: visible !important;
        }
        /* Ensure QR code size is preserved over general img rule */
        #htPixQRCode img, #htPixSideQRCode img { break-inside: avoid; }
        @media print {
            body { margin: 0; }
        }
    </style>
</head>
<body class="ht-print-doc">
    ${headerHtml}
    <div>${fb}</div>
    <div class="cited-text">${fs}</div>
    <script>
        window.__ht_printGuard=false;
        function __ht_doPrint(){ if(window.__ht_printGuard) return; window.__ht_printGuard=true; try{ window.focus(); }catch(e){} try{ window.print(); }catch(e){} }
        window.addEventListener('load', function(){ setTimeout(__ht_doPrint, 500); });
        setTimeout(function(){ if(document.readyState==='complete'){ __ht_doPrint(); } }, 900);
    </script>
</body>
</html>`;
}
function htPrintContent(header, body)
{
    try {
        if (!header || !body) {
            throw new Error('Header and body selectors are required');
        }

        const $header = $(header);
        const $body = $(body);
        const $sources = $(".right-sources");

        if (!$header.length || !$body.length || !$sources.length) {
            throw new Error('Required elements not found in the DOM');
        }

        const pageHeader = $header.html();
        const pageBody = $body.html();
        let pageCitation = $sources.html();

        // Process all source maps
        const sourceMaps = [
            { map: primarySourceMap, id: 'tree-source' },
            { map: refSourceMap, id: 'tree-ref' },
            { map: holyRefSourceMap, id: 'tree-holy-ref' },
            { map: smSourceMap, id: 'tree-sm-ref' }
        ];

        sourceMaps.forEach(({ map, id }) => {
            pageCitation = htFillSourceContentToPrint(pageCitation, map, id);
        });

        // Fix images not visible when printing first page (index.html + main.json): ensure absolute URLs and preserve original size
        // Capture header's computed style to preserve title size in print (fix title not same size as main page)
        let headerStyle = '';
        try {
            const headerEl = $header[0];
            if (headerEl) {
                const cs = window.getComputedStyle(headerEl);
                headerStyle = `font-size:${cs.fontSize};font-weight:${cs.fontWeight};font-family:${cs.fontFamily};`;
            }
        } catch(e) {}
        const printDocument = htBuildPrintDocument(pageHeader, pageBody, pageCitation, headerStyle);

        // Viewer (src/viewer): print using viewer screen (no external browser).
        var isViewer = false;
        try {
            isViewer = (typeof window.__ht_token !== 'undefined' && !!window.__ht_token) || typeof closeWindow === 'function' || (window.external && typeof window.external.invoke === 'function');
        } catch(e) {}
        if (isViewer) {
            var printWindow = null;
            try{ printWindow = window.open('about:blank', '_blank'); }catch(e){ printWindow=null; }
            if(printWindow && typeof printWindow.location === 'undefined'){
                try{ if(!printWindow.closed) printWindow.close(); }catch(e){}
                printWindow = null;
            }
            // Do not fail if popup was blocked - the server-side store path does not
            // require a pre-opened window. Popup blockers trigger when this function is
            // delegated from the viewer top bar (user gesture lost across frames).
            var tk = window.__ht_token || '';
            try { if(!tk) tk = sessionStorage.__ht_token || ''; } catch(e2) {}
            var headers = {'Content-Type': 'text/html'};
            if(tk) headers['X-HT-Token'] = tk;
            fetch('/api/print/store', {method:'POST', headers: headers, body: printDocument})
                .then(function(r){ if(!r.ok) throw new Error('store failed '+r.status); return r.text(); })
                .then(function(p){
                    var fullUrl = window.location.origin + p;
                    if(printWindow && typeof printWindow.location !== 'undefined' && printWindow.location){
                        try{ printWindow.location.href = fullUrl; return; }catch(e){}
                    }
                    if(printWindow && !printWindow.closed){
                        try{ printWindow.document.write(printDocument); printWindow.document.close(); return; }catch(e){}
                    }
                    try{ if(window.parent && window.parent !== window && typeof window.parent.open === 'function'){ try{ window.parent.open(fullUrl, '_blank'); return; }catch(e){} } }catch(e){}
                    try{ if(window.top && window.top !== window && typeof window.top.open === 'function'){ try{ window.top.open(fullUrl); return; }catch(e){} } }catch(e){}
                    try{ window.open(fullUrl, '_blank'); return; }catch(e2){}
                    try{ window.location.href = fullUrl; return; }catch(e){}
                    try{ fallbackWindowPrint(); }catch(e){ console.error('Printing failed:', e); alert('Printing failed: '+e.message); }
                })
                .catch(function(err){
                    console.error('Viewer print fallback failed', err);
                    if(printWindow && !printWindow.closed){
                        try{ printWindow.document.write(printDocument); printWindow.document.close(); return; }catch(e){}
                    }
                    try{ fallbackWindowPrint(); }catch(e){ console.error('Printing failed:', e); alert('Printing failed: '+e.message); }
                });
            return;
        }
        function fallbackWindowPrint(){
            const printWindow = window.open('', 'PRINT', 'height=600,width=800');
            if (!printWindow) {
                throw new Error('Popup blocked. Please allow popups for this site.');
            }
            printWindow.document.write(printDocument);
            printWindow.document.close();
        }
        fallbackWindowPrint();

    } catch (error) {
        console.error('Printing failed:', error);
        alert('Printing failed: ' + error.message);
    }
}

//
//    Date Section
//

function htShowDateRef()
{
    var src = "John Walker - Fourmilab . [ Accessed on Apr 26, 2024 ]. Retrieved from <a href=\"https://www.fourmilab.ch/documents/calendar/\" target=\"_blank\">https://www.fourmilab.ch/documents/calendar/</a>"
    $("#tree-ref").html(src);
}

function htUpdateCurrentDateOnIndex()
{
    var current_time = Math.floor(Date.now()/1000);
    var local_lang = $("#site_language").val();
    var local_calendar = $("#site_calendar").val();
    // 'long' renders the full month name on the top current date
    // (e.g. "October 17, 2026" instead of "Oct 17, 2026").
    var text = htConvertDate(local_calendar, local_lang, current_time, undefined, undefined, 'long');
    $("#current_day").html(text+" <sup><a href=\"#\" onclick=\"htCleanSources(); htShowDateRef();  return false;\">Walker, J.</a></sup>");
}

// Returns the Unix timestamp (seconds) of the Sunday that starts the
// current local week. Calendar figures use this as their first day.
function htCalendarWeekStart()
{
    var now = new Date();
    now.setHours(0, 0, 0, 0);
    now.setDate(now.getDate() - now.getDay());
    return Math.floor(now.getTime() / 1000);
}

// Localized row label for multi-week calendar figures.
function htCalendarWeekLabel(locale)
{
    var lang = locale || '';
    if (lang.indexOf('pt') === 0 || lang.indexOf('es') === 0) {
        return 'Semana';
    }
    return 'Week';
}

// Weekday names for calendars that use names distinct from the page
// locale. The arrays start on Sunday, matching the figures in the lessons.
function htCalendarWeekdayNames(locale, calendar, start)
{
    var names = null;
    switch (calendar) {
        case 'hebrew':
            names = ["Yom Rishon", "Yom Sheni", "Yom Shlishi", "Yom Revi'i", "Yom Chamishi", "Yom Shishi", "Shabbat"];
            break;
        case 'islamic':
            names = ISLAMIC_WEEKDAYS;
            break;
        case 'persian':
            names = PERSIAN_WEEKDAYS;
            break;
        case 'shaka':
            names = INDIAN_CIVIL_WEEKDAYS;
            break;
        case 'chinese':
            names = ["Xingqi Ri", "Xingqi Yi", "Xingqi Er", "Xingqi San", "Xingqi Si", "Xingqi Wu", "Xingqi Liu"];
            break;
        case 'japanese':
            names = ["Nichiyobi", "Getsuyobi", "Kayobi", "Suiyobi", "Mokuyobi", "Kinyobi", "Doyobi"];
            break;
        default:
            names = null;
            break;
    }
    if (names && names.length >= 7) {
        var overrides = [];
        for (var n = 0; n < 7; n++) {
            overrides.push(names[n].charAt(0).toUpperCase() + names[n].slice(1));
        }
        return overrides;
    }
    var result = [];
    var baseDate = new Date(start * 1000);
    baseDate.setHours(0, 0, 0, 0);
    for (var d = 0; d < 7; d++) {
        var date = new Date(baseDate.getTime());
        date.setDate(date.getDate() + d);
        try {
            result.push(new Intl.DateTimeFormat(locale, { weekday: 'short', calendar: calendar }).format(date));
        } catch (e) {
            result.push(new Intl.DateTimeFormat(locale, { weekday: 'short' }).format(date));
        }
    }
    return result;
}

// Draws a one-week or multi-week calendar into `target`. The cells keep the
// lesson's counting sequence (1 to 7, or 1 to 28); only the weekday labels
// follow the calendar selected in #site_calendar. The start date and week
// count are stored on the container so htRefreshCalendarFigures() can
// redraw every figure after a calendar change without page-specific code.
function htWriteCalendarFigure(target, startUnix, weeks)
{
    var container = (target && target.jquery) ? target : $(target);
    if (!container.length) {
        return;
    }
    var locale = $('#site_language').val() || 'en-US';
    var calendar = $('#site_calendar').val() || 'gregory';
    var weekCount = parseInt(weeks, 10);
    if (isNaN(weekCount) || weekCount < 1) {
        weekCount = 1;
    }
    var start = parseInt(startUnix, 10);
    if (isNaN(start)) {
        start = htCalendarWeekStart();
    }
    container.attr('data-ht-calendar-start', start);
    container.attr('data-ht-calendar-weeks', weekCount);

    var dayNames = htCalendarWeekdayNames(locale, calendar, start);
    var weekLabel = htCalendarWeekLabel(locale);
    var baseDate = new Date(start * 1000);
    baseDate.setHours(0, 0, 0, 0);
    var html = '<table class="htCalendarTable"><thead><tr><th class="htCalendarWeekHeader" scope="col"></th>';
    for (var h = 0; h < dayNames.length; h++) {
        html += '<th scope="col">' + dayNames[h] + '</th>';
    }
    html += '</tr></thead><tbody>';
    for (var w = 0; w < weekCount; w++) {
        html += '<tr><th scope="row" class="htCalendarWeekLabel">' + weekLabel + ' ' + (w + 1) + '</th>';
        for (var day = 0; day < 7; day++) {
            var dayNumber = w * 7 + day + 1;
            var cellDate = new Date(baseDate.getTime());
            cellDate.setDate(cellDate.getDate() + dayNumber - 1);
            var longDate = htConvertDate(calendar, locale, Math.floor(cellDate.getTime() / 1000), undefined, undefined, 'long');
            html += '<td title="' + String(longDate).replace(/"/g, '&quot;') + '">' + dayNumber + '</td>';
        }
        html += '</tr>';
    }
    html += '</tbody></table>';
    container.html(html);
}

// Redraws all calendar figures created with htWriteCalendarFigure().
function htRefreshCalendarFigures()
{
    $('.htCalendarFigure').each(function() {
        var container = $(this);
        var start = container.attr('data-ht-calendar-start');
        if (start !== undefined && start !== null && start !== '') {
            htWriteCalendarFigure(container, start, container.attr('data-ht-calendar-weeks'));
        }
    });
}

function htAdjustGregorianZeroYear(text)
{
    if (typeof text !== 'string' || !text.trim()) {
        return text || '';
    }

    const parts = text.trim().split(/\s+/);
    if (parts.length <= 1) {
        return '0';
    }

    parts[parts.length - 1] = '0';
    return parts.join(' ');
}

// JavaScript Date objects can only represent about +/-271,821 years, so
// Intl.DateTimeFormat fails ("Invalid time value" or "NaN") for very old
// dates such as -2500000. The Julian-day arithmetic converters
// (jd_to_islamic, jd_to_hebrew, ...) in js/calendar.js still work for any
// date, so this helper renders those out-of-range dates: it converts the
// date arithmetically and then formats a reference date that Intl can
// handle, substituting the real day/year tokens. The reference keeps the
// same month name (Islamic and Persian months always have the same name
// for a given index; Hebrew months keep their names as long as the
// reference year has the same leap-year structure - Adar I vs Adar and the
// extra month 13 exist only in leap years).
function htFormatOutOfRangeCalendar(calendarType, locale, julianDays, dateStyle)
{
    var target = undefined;
    var referenceJd = 0;
    switch (calendarType) {
        case "islamic":
            target = jd_to_islamic(julianDays);
            // Day 1 keeps the reference inside month target[1] even when that
            // month is short; the day token is replaced below anyway.
            referenceJd = islamic_to_jd(1447, target[1], 1);
            break;
        case "hebrew":
            target = jd_to_hebrew(julianDays);
            referenceJd = htHebrewReferenceJd(target[1], hebrew_leap(target[0]));
            break;
        case "persian":
            target = jd_to_persian(julianDays);
            referenceJd = persian_to_jd(1404, target[1], 1);
            break;
        default:
            // Gregorian: the reference year is always CE positive, so no era
            // token is emitted here; the caller appends the BC suffix and
            // replaces zero years exactly like the in-range code path.
            target = jd_to_gregorian(julianDays);
            referenceJd = gregorian_to_jd(2000, target[1], 1);
            break;
    }
    if (!target || isNaN(target[0])) {
        return '';
    }

    var refDate = jd_to_gregorian(referenceJd);
    var ct = new Date(refDate[0], refDate[1] - 1, refDate[2], 0, 0, 0);
    ct.setFullYear(refDate[0], refDate[1] - 1, refDate[2]);
    if (isNaN(ct.getTime())) {
        return (target[0] < 0) ? Math.abs(target[0]) + " " : target[0] + "";
    }

    var parts = new Intl.DateTimeFormat(locale, { dateStyle: dateStyle, calendar: calendarType }).formatToParts(ct);
    var text = "";
    for (var i = 0; i < parts.length; i++) {
        var part = parts[i];
        if (part.type == "day") {
            text += target[2];
        } else if (part.type == "year") {
            if (calendarType == "gregory") {
                // Historical convention: no year zero, so a negative
                // astronomical year renders as the next positive year (-44
                // becomes "45"); the BC suffix is added by the caller.
                text += (target[0] < 0) ? Math.abs(target[0]) + 1 : target[0];
            } else {
                text += target[0];
            }
        } else {
            text += part.value;
        }
    }
    return text;
}

// htHebrewReferenceJd picks a jump-off Julian day for formatting a Hebrew
// month name: a recent calendar year with the same leap-year structure as
// the target year (non-leap for months 1..12, leap when the target year is
// a leap year - needed for month 12/Adar I and for the 13th month).
function htHebrewReferenceJd(month, needLeapYear)
{
    var limit = needLeapYear ? 13 : 12;
    for (var year = 5760; year <= 5790; year++) {
        if (hebrew_leap(year) === needLeapYear) {
            if (month <= limit) {
                return hebrew_to_jd(year, month, 1);
            }
        }
    }
    return hebrew_to_jd(needLeapYear ? 5779 : 5760, Math.min(month, limit), 1);
}

function htConvertDate(calendarType, locale, unixEpoch, julianEpoch, gregorianDate, dateStyle)
{
    if (!calendarType || !locale) {
        console.error('Missing required parameters: calendarType and locale');
        return '';
    }

    // Calendar dates are always displayed with the full month name
    // ("October 17, 2026", "Safar 16, 2577368 BC").  Callers that explicitly
    // need another style can still pass one.
    if (dateStyle === undefined) {
        dateStyle = 'long';
    }

    var ct = undefined;
    var intEpoch = undefined;
    var jd = undefined;
    if (unixEpoch != undefined) {
        intEpoch = parseInt(unixEpoch);
        ct = new Date(0);
        jd = calcUnixTime(intEpoch);
    } else if (julianEpoch != undefined) {
        intEpoch = parseInt(julianEpoch);
        jd = calcJulian(julianEpoch);
        ct = new Date(jd[0], jd[1], jd[2]);
    } else if (gregorianDate != undefined) {
        intEpoch = gregorian_to_jd(gregorianDate[0], gregorianDate[1], gregorianDate[2]);
        jd = calcJulian(intEpoch);
        // Pass month index instead index
        ct = new Date(gregorianDate[0], gregorianDate[1] - 1, gregorianDate[2], 0, 0, 0);
        // reset to avoid wrong values
        ct.setFullYear(gregorianDate[0], gregorianDate[1] - 1, gregorianDate[2]);
    } else {
        return;
    }

    ct.toLocaleString(locale, { timeZone: 'UTC' });
    var julianDays = gregorian_to_jd(jd[0], jd[1], jd[2]);

    var text = "";
    var year = " "+keywords[43];
    var mesoamericanPeriod = 0;
    var isHispanic = (calendarType == "hispanic");
    switch(calendarType) {
        case "gregory":
        case "hebrew":
        case "islamic":
        case "persian":
            break;
        case "julian":
            text = julianDays + " " + keywords[41];
            return text;
        case "emesoamerican":
            mesoamericanPeriod = jd_to_extended_mayan_count(julianDays);
        case "mesoamerican":
            if (mesoamericanPeriod == 0) {
                mesoamericanPeriod = jd_to_mayan_count(julianDays);
            }
            var haab = jd_to_mayan_haab(julianDays);
            var tzolkin = jd_to_mayan_tzolkin(julianDays);
            text = mesoamericanPeriod[0] + "." + mesoamericanPeriod[1]+ "." + mesoamericanPeriod[2]+ "." + mesoamericanPeriod[3]+ "." + mesoamericanPeriod[4]+ "." + mesoamericanPeriod[5]+ "." + mesoamericanPeriod[6]+ "." + mesoamericanPeriod[7] + " ( Haab: " +haab[1]+ " "+MAYAN_HAAB_MONTHS[haab[0] - 1] + ", Tzolkin: "+tzolkin[1] + " " + MAYAN_TZOLKIN_MONTHS[tzolkin[0] - 1]+ " )";
            return text;
        case "french":
            var frCals = jd_to_french_revolutionary(julianDays);
            year = (frCals[0] < 0 ) ? Math.abs(frCals[0]) + " "+ keywords[43] : frCals[0]; 

            text = "Année " + year + " Mois "+frMonth[frCals[1]]+ " Décade "+frDecade[frCals[2]]+" Jour "+ frDay[((frCals[1] <= 12) ? frCals[3] : (frCals[3] + 11))];
            return text;
        case "shaka":
            var indianCal = jd_to_indian_civil(julianDays);
            year = (indianCal[0] < 0 ) ? Math.abs(indianCal[0]) + " "+ keywords[43]  : indianCal[0]; 

            text = indianCal[2] + "."+indianMonths[indianCal[1] - 1]+ "."+year;
            return text;
        case "inca":
            var inc = jd_to_inca(julianDays);
            year = (inc[0] < 0) ? Math.abs(inc[0]) + " " + keywords[43] : inc[0];
            text = inc[2] + " " + incaMonths[inc[1]] + ", " + year;
            return text;
        case "aymara":
            var ayc = jd_to_aymara(julianDays);
            year = (ayc[0] < 0) ? Math.abs(ayc[0]) + " " + keywords[43] : ayc[0];
            text = ayc[2] + " " + aymaraMonths[ayc[1]] + ", " + year;
            return text;
        case "mapuche":
            var mapc = jd_to_mapuche(julianDays);
            year = (mapc[0] < 0) ? Math.abs(mapc[0]) + " " + keywords[43] : mapc[0];
            text = mapc[2] + " " + mapucheMonths[mapc[1]] + ", " + year;
            return text;
        case "javanese":
            var javc = jd_to_javanese(julianDays);
            year = (javc[0] < 0) ? Math.abs(javc[0]) + " " + keywords[43] : javc[0];
            text = javc[2] + " " + javaneseMonths[javc[1]] + ", " + year;
            return text;
        case "japanese":
            var jpc = jd_to_japanese(julianDays);
            year = (jpc[0] < 0) ? Math.abs(jpc[0]) + " " + keywords[43] : jpc[0];
            var gregYear_j = jpc[0] - 660;
            var nengo = japaneseNengo(gregYear_j, jpc[1]);
            text = jpc[2] + " " + japaneseMonths[jpc[1]] + ", " + year;
            if (nengo) text += " (" + nengo.year + " " + nengo.name + ")";
            return text;
        case "chinese":
            var tzOffset = -new Date().getTimezoneOffset() / 60;
            var chc = jd_to_chinese(julianDays, tzOffset);
            // The sexagenary cycle repeats for negative (BC) years too, so
            // reduce the index with a positive modulo; JavaScript's % keeps
            // the sign of the dividend and would index chineseStems[-2].
            var stemIdx = ((chc[0] - 2) % 10 + 10) % 10;
            var branchIdx = ((chc[0] - 2) % 12 + 12) % 12;
            year = (chc[0] < 0) ? Math.abs(chc[0]) + " " + keywords[43] : chc[0];
            var stem = chineseStems[stemIdx];
            var branch = chineseBranches[branchIdx];
            var animal = chineseAnimals[branchIdx];
            text = stem + "-" + branch + " (" + animal + ") (" + chineseMonths[chc[1]] + "), " + chc[2] + ", " + year;
            return text;
        case "hispanic":
            // The Hispanic era is 38 years ahead of the Gregorian calendar.
            // Shift the calendar date (not a fixed number of seconds/days),
            // so 1131 AD becomes Era 1169.  A 29 February that does not
            // exist in the target year falls back to 28 February.
            var hispanicYear = jd[0] + 38;
            var hispanicMonth = jd[1];
            var hispanicDay = jd[2];
            if (hispanicMonth == 2 && hispanicDay == 29 &&
                !leap_gregorian(hispanicYear)) {
                hispanicDay = 28;
            }
            jd = new Array(hispanicYear, hispanicMonth, hispanicDay);
            julianDays = gregorian_to_jd(hispanicYear, hispanicMonth, hispanicDay);
            calendarType = "gregory";
            break;
        default:
            calendarType = "gregory";
            break;
    }

    if (isHispanic) {
        // Rebuild the Date from the shifted calendar date: setUTCSeconds()
        // below would discard the era offset for unix epochs.
        ct = new Date(jd[0], jd[1] - 1, jd[2], 0, 0, 0);
        ct.setFullYear(jd[0], jd[1] - 1, jd[2]);
    } else if (unixEpoch != undefined) {
        ct.setUTCSeconds(intEpoch);
    }

    var dateOutOfRange = isNaN(ct.getTime());
    if (dateOutOfRange) {
        // The requested moment does not fit in a Date object: fall back to
        // the pure Julian-day arithmetic conversion so ancient dates (e.g.
        // the Islamic calendar at -2500000) never render as "NaN".
        text = htFormatOutOfRangeCalendar(calendarType, locale, julianDays, dateStyle);
    } else {
        text = new Intl.DateTimeFormat(locale, { dateStyle: dateStyle, calendar: calendarType }).format(ct);
    }

    if (calendarType == "gregory") { 
        var yearValue = dateOutOfRange ? jd[0] : ct.getFullYear();
        if (yearValue < 0) {
            text += " "+keywords[43];
        } else if (yearValue == 0) {
            text = htAdjustGregorianZeroYear(text);
        }
    }

    return text;
}

function htConvertGregorianYearToJD(gregoryYear)
{
    var ct = new Date();
    if (gregoryYear != "now") {
        var year = parseInt(gregoryYear);
        // Only the month/day of "today" is taken from ct here, so for years
        // beyond what a Date can hold (about +/-271,821 years) skip the
        // setYear() call: it would make ct invalid (NaN month/day) and the
        // Julian day below would become NaN. The year is converted purely
        // arithmetically by gregorian_to_jd instead.
        var month = ct.getMonth();
        var day = ct.getDate();
        if (isNaN(year)) {
            return gregorian_to_jd(year, month, day);
        }
        ct.setYear(year);
        if (isNaN(ct.getTime())) {
            return gregorian_to_jd(year, month, day);
        }
    }
    // gregorian to jd will subtract an year before to convert
    return gregorian_to_jd(gregoryYear, ct.getMonth(), ct.getDate());
}

function htConvertGregorianYear(test, gregoryYear)
{
    var year = 0;
    if (gregoryYear != "now") {
        year = parseInt(gregoryYear);
    } else {
        var ct = new Date();
        year = ct.getFullYear();
    }
    var jd = htConvertGregorianYearToJD(year);
    var text = "";
    if (test == "gregory")  {
        if (year >= 0) {
            text += year;
        } else {
            text += Math.abs(year)+" "+keywords[43];
        }
    } else {
        var converted = undefined;
        var mesoamericanPeriod = 0;
        switch(test) {
            case "hebrew":
                converted = jd_to_hebrew(jd);
                break;
            case "islamic":
                converted = jd_to_islamic(jd);
                break;
            case "persian":
                converted = jd_to_persian(jd);
                break;
            case "chinese":
                var tzOffset = -new Date().getTimezoneOffset() / 60;
                converted = jd_to_chinese(jd, tzOffset);
                break;
            case "inca":
                converted = jd_to_inca(jd);
                break;
            case "aymara":
                converted = jd_to_aymara(jd);
                break;
            case "mapuche":
                converted = jd_to_mapuche(jd);
                break;
            case "javanese":
                converted = jd_to_javanese(jd);
                break;
            case "japanese":
                converted = jd_to_japanese(jd);
                break;
            case "julian":
                text = jd + " " + keywords[41];
                return text;
            case "emesoamerican":
                mesoamericanPeriod = jd_to_extended_mayan_count(jd);
            case "mesoamerican":
                if (mesoamericanPeriod == 0) {
                    mesoamericanPeriod = jd_to_mayan_count(jd);
                }

                var haab = jd_to_mayan_haab(jd);
                var tzolkin = jd_to_mayan_tzolkin(jd);
                text = mesoamericanPeriod[0] + "." + mesoamericanPeriod[1]+ "." + mesoamericanPeriod[2]+ "." + mesoamericanPeriod[3]+ "." + mesoamericanPeriod[4]+ "." + mesoamericanPeriod[5]+ "." + mesoamericanPeriod[6]+ "." + mesoamericanPeriod[7] + " ( Haab: " +haab[1]+ " "+MAYAN_HAAB_MONTHS[haab[0] - 1] + ", Tzolkin: "+tzolkin[1] + " " + MAYAN_TZOLKIN_MONTHS[tzolkin[0] - 1]+ " )";
                return text;
            case "french":
                var frCals = jd_to_french_revolutionary(jd);
                year = (frCals[0] < 0 ) ? Math.abs(frCals[0]) + " "+ keywords[43] : frCals[0]; 
    
                text = "" + year;
                return text;
            case "shaka":
                var indianCal = jd_to_indian_civil(jd);
                year = (indianCal[0] < 0 ) ? Math.abs(indianCal[0]) + " "+  keywords[43] : indianCal[0]; 
    
                text = ""+year;
                return text;
            case "hispanic":
                converted = new Array(""+(parseInt(year) + 38));
                break;
            default:
                return undefined;
        }
        if (converted && converted[0] !== undefined) {
            if (converted[0] >= 0) {
                text += converted[0];
            } else {
                text += Math.abs(converted[0])+" "+keywords[43];
            }
        }
    }
    return text;
}

function htConvertGregorianDate(test, locale, year, month, day)
{
    var useYear = "";
    if (year != "now") {
        useYear = parseInt(year);
    } else {
        var ct = new Date();
        useYear = ct.getFullYear();
    }
    var dateArr = new Array(useYear, month, day);
    return htConvertDate(test, locale, undefined, undefined, dateArr);
}

function htConvertUnixDate(test, locale, unixEpoch)
{
    return htConvertDate(test, locale, unixEpoch, undefined, undefined);
}

function htConvertJulianDate(test, locale, julianEpoch)
{
    return htConvertDate(test, locale, undefined, julianEpoch, undefined);
}


//
//    Link Section
//

function htMountCurrentLinkBasis(familyID, id)
{
    const url = window.location.href;
    var remove = url.search("#");
    if (remove < 0) {
        remove = url.search("\\?");
    }

    var userURL = (remove > 0 )? url.substring(0, remove) : url;

    userURL += "?page=tree&arg="+familyID;

    if (id) {
        var myTree = url.search("page=tree");
        if (myTree >= 0) {
            userURL += "&person_id=" + id;
        }
    }

    return userURL;
}

function htSetCurrentLinkBasis(familyID, id, finalURL)
{
    const myURL = (finalURL == undefined) ? htMountCurrentLinkBasis(familyID, id) : finalURL;
    window.history.replaceState(null, null, myURL);

    return false;
}

function htCopyLink(familyID, id, changeTextId)
{
    var userURL = htMountCurrentLinkBasis(familyID, id);
    htSetCurrentLinkBasis(familyID, id, userURL);

    userURL += "&lang="+$('#site_language').val()+"&cal="+$('#site_calendar').val();

    var temp = $("<input>");
    $("body").append(temp);
    temp.val(userURL).select();
    document.execCommand("copy");
    temp.remove();

    const $link = $("#"+changeTextId);
    const originalText = $link.text();

    $link.text(keywords[133]);
    setTimeout(() => {
        $link.text(originalText);
    }, 3000);

    return false;
}

//
//    Source Section
//

function htLoadSources(data, arg, page)
{
    if (data.sources) {
        data.sources.forEach(source => {
            htLoadPage(source, 'json', 'source', false);
        });
        return;
    }

    if (arg !== 'source') {
        return;
    }

    if (!data) {
        console.warn('Invalid data structure provided to htLoadSources');
        return;
    }

    const sourceMappings = [
        { map: primarySourceMap, sources: data.primary_sources },
        { map: refSourceMap, sources: data.reference_sources },
        { map: holyRefSourceMap, sources: data.religious_sources },
        { map: smSourceMap, sources: data.social_media_sources }
    ];

    sourceMappings.forEach(({ map, sources }) => {
        htFillMapSource(map, sources || []);
    });

    if (page && page.length === 36) {
        genealogicalStats.primary_src = data.primary_sources?.length || 0;
        genealogicalStats.reference_src = data.reference_sources?.length || 0;
        genealogicalStats.holy_src = data.religious_sources?.length || 0;
        genealogicalStats.social_media_src = data.social_media_sources?.length || 0;
    }
}

function htFillHistorySources(divId, histID, history, useClass)
{
    const localLang = $("#site_language").val();
    const localCalendar = $("#site_calendar").val();
    if (history) {
        for (const i in history) {
            var localObj = history[i];
            var text = (localObj.text != undefined && localObj.format != undefined) ? htParagraphFromObject(localObj, localLang, localCalendar) : "<p>"+localObj+"</p>";
            if (typeof text === "string" && text.indexOf("<math") >= 0) {
                $(histID).append("<div class=\""+useClass+"\"><table style=\"margin: 0 auto;\"><tr><td>"+text+"</td></tr></table></div>");
            } else {
                $(histID).append("<div class=\""+useClass+"\">"+text+"</div>");
            }
        }
    }
}

function htFillMapSource(myMap, data)
{
    if (!data) {
        return;
    }

    const currentLanguage = $("#site_language").val();
    const currentCalendar = $("#site_calendar").val();
    for (const i in data) {
        var ids = myMap.has(data[i].id);
        if (ids == false) {
            var finalDate = "";
            if (data[i].date != undefined ) {
                var dateVector = data[i].date.split('-');
                if (dateVector.length == 3) {
                    finalDate = htConvertGregorianDate(currentCalendar, currentLanguage, dateVector[0], dateVector[1], dateVector[2]);
                }
            } else if  (data[i].date_time != undefined ){
                var dateVector = data[i].date_time.split('-');
                if (dateVector.length == 3) {
                    finalDate = htConvertGregorianDate(currentCalendar, currentLanguage, dateVector[0], dateVector[1], dateVector[2]);
                }
            }
            myMap.set(data[i].id, {"citation" : data[i].citation, "date" : finalDate, "url" : data[i].url});
        }
    }
}

function htLoadSource(divID, sourceMap, listMap, theID)
{
    $(divID).html("");
    var ps = listMap.has(theID);
    if (ps) {
        var localMap = listMap.get(theID);
        var arr = localMap.split(';');
        if (arr.length > 0 ) {
            for (let i = 0 ; i < arr.length; i++) {
                htFillSource(divID, sourceMap, arr[i]);
            }
        }
    }
}

function htFillSource(divID, sourceMap, id)
{
    const src = sourceMap.get(id);
    if (src) {
        var dateValue = ". ";
        if (src.date_time && src.date_time.length > 0) {
            dateValue = ". [ "+keywords[22]+" "+src.date_time+" ]";
        }
        var urlValue = "";
        if (src.url && src.url.length > 0) {
            var linkUrl = src.url;
            if (linkUrl.indexOf("index.html") === 0 && linkUrl.indexOf("lang=") < 0) {
                var siteLang = "";
                try { siteLang = $('#site_language').val(); } catch (e) { siteLang = ""; }
                if (siteLang) {
                    linkUrl += (linkUrl.indexOf("?") >= 0 ? "&" : "?") + "lang=" + encodeURIComponent(siteLang);
                }
                // "/index.html" redirects to "/": link to the final address,
                // so search engines find only one URL for each page.
                linkUrl = linkUrl.replace(/^index\.html\?/, "?");
            }
            urlValue += ". "+keywords[23]+" <a target=\"_blank\" href=\""+linkUrl+"\"> "+src.url+"</a>";
        }
        $(divID).append("<p>"+src.citation+""+dateValue +""+urlValue+"</p>");
    }
}

//
//    Mount Family Page Section
//

function htAppendFamilyParentsData(prefix, id, familyID, table, page) {
    const urlLang = htSafeParam($('#site_language').val());
    const urlCal = htSafeParam($('#site_calendar').val());
    var parents = table.parents;
    for (const i in parents) {
        var couple = parents[i];
        var parents_id = prefix+"-parents-"+id;
        var father = couple.father_id;
        var mother = couple.mother_id;
        if (!father && !mother) {
            $("#"+prefix+"-"+id).append("<div id=\""+parents_id+"\" class=\"tree-real-family-text\"><p><b>"+keywords[0] + "</b>: " + keywords[10]+"</p></div>");
        } else {
            var parentsLink = "";
            var name = "";
            if (father && couple.father_family.length > 0) {
                parents_id += father + "-";
                name = personNameMap.get(father);
                if (name) {
                    if (couple.father_family != undefined && couple.father_family.length > 0) {
                        if (couple.father_family == familyID || (couple.father_external_family_file != undefined && couple.father_external_family_file == false)) {
                            parentsLink += "<a href=\"javascript:void(0);\" onclick=\"htScrollTree('#name-"+father+"'); htSetCurrentLinkBasis('"+page+"', '"+father+"',"+undefined+");\">" +name+"</a>";
                        } else {
                            parentsLink += "<a target=\"_blank\" href=\"?page=tree&arg="+couple.father_family+"&person_id="+father+"&lang="+urlLang+"&cal="+urlCal+"\" onclick=\"htLoadPage('tree', 'html', '"+couple.father_family+"&person_id="+father+"', false); return false;\">"+name+"</a>";
                        }
                    } else {
                        parentsLink += couple.father_name || "";
                    }
                } else if (couple.father_name && couple.father_family && couple.father_family != familyID && couple.father_family > 0) {
                    parentsLink += "<a target=\"_blank\" href=\"?page=tree&arg="+couple.father_family+"&person_id="+father+"&lang="+urlLang+"&cal="+urlCal+"\" onclick=\"htLoadPage('tree', 'html', '"+couple.father_family+"&person_id="+father+"', false); return false;\">"+couple.father_name+"</a>";
                } else {
                    parentsLink += couple.father_name || "";
                }
            } else {
            parentsLink += couple.father_name || "";
            }
            parents_id += "-";

            if (mother) {
                parents_id += mother + "-";
                name = personNameMap.get(mother);
                if (name) {
                    if (couple.mother_family != undefined && couple.mother_family.length > 0) {
                        if (couple.mother_family == familyID || (couple.mother_external_family_file != undefined && couple.mother_external_family_file == false)) {
                            parentsLink += " & <a href=\"javascript:void(0);\" onclick=\"htScrollTree('#name-"+mother+"'); htSetCurrentLinkBasis('"+page+"', '"+mother+"',"+undefined+");\">" +name+"</a>";
                        } else {
                            parentsLink += " & <a target=\"_blank\" href=\"?page=tree&arg="+couple.mother_family+"&person_id="+mother+"&lang="+urlLang+"&cal="+urlCal+"\" onclick=\"htLoadPage('tree', 'html', '"+couple.mother_family+"&person_id="+mother+"', false); return false;\">"+name+"</a>";
                        }
                    } else {
                        parentsLink += " & " +name;
                    }
                } else if (couple.mother_name && couple.mother_family && couple.mother_family != familyID && couple.mother_family > 0) {
                    parentsLink += " & <a target=\"_blank\" href=\"?page=tree&arg="+couple.mother_family+"&person_id="+mother+"&lang="+urlLang+"&cal="+urlCal+"\" onclick=\"htLoadPage('tree', 'html', '"+couple.mother_family+"&person_id="+mother+"', false); return false;\">"+couple.mother_name+"</a>";
                } else {
                    parentsLink += " & " +(couple.mother_name || "");
                }
            }

            var use_keyword;
            var use_class;
            if (couple.type == "theory") {
                use_keyword = keywords[0];
                use_class = "tree-real-family-text";
            } else {
                use_keyword = keywords[1];
                use_class = "tree-hipothetical-family-text";
            }

            if (parentsLink.length == 0) {
                parentsLink += (couple.father_name || "")+" & "+(couple.mother_name || "");
            }
            $("#"+prefix+"-"+id).append("<div id=\""+parents_id+"\" class=\""+use_class+"\"><p><b>"+use_keyword + "</b>: " +parentsLink+"</p></div>");
        }
    }
}

function htAppendFamilyMarriagesData(prefix, id, familyID, table, page) {
    const urlLang = htSafeParam($('#site_language').val());
    const urlCal = htSafeParam($('#site_calendar').val());
    var marriages = table.marriages;
    const localLang = $("#site_language").val();
    const localCalendar = $("#site_calendar").val();

    genealogicalStats.marriages += marriages.length;
    for (const i in marriages) {
        var marriage = marriages[i];
        // The spouse id alone is not unique: the same spouse can marry two
        // people of the file, so the container also carries the owner id.
        var rel_id = prefix+"-relationship-"+id+"-"+marriage.id;

        var marriage_class;
        var type = marriage.type; 
        var official = marriage.official; 
        var marriage_keyword;

        if (marriage.id == undefined) {
            $("#"+prefix+"-"+id).append("<div id=\""+rel_id+"\" class=\"tree-real-family-text\"><p><b>"+keywords[17]+"</b>: "+keywords[19]+"</p></div>");
        } else {
            var msg = "";
            if (type == "theory") {
                marriage_class = "tree-real-family-text";
                marriage_keyword = keywords[17];
            } else {
                marriage_class = "tree-hipothetical-family-text";
                marriage_keyword = keywords[18];
                msg = "<div class=\"no_personal_events_class\"><p>"+keywords[102]+keywords[96]+keywords[98]+"</p></div>";
            }

            if (official != undefined && official == false) {
                marriage_keyword = keywords[86];
            }
            var marriageLink = "";
            var datetime = "";
            if (marriage.date_time != undefined && marriage.date_time.sources != null) {
                datetime = htMountPersonEvent(" ", marriage.date_time, localLang, localCalendar);
            }

            if (marriage.family_id == undefined || marriage.family_id.length == 0 || familyID == undefined) {
                marriageLink = marriage.name;
            } else if ((familyID == marriage.family_id) || (marriage.external_family_file != undefined && marriage.external_family_file == false)) {
                marriageLink = "<a href=\"javascript:void(0);\" onclick=\"htScrollTree('#name-"+marriage.id+"'); htSetCurrentLinkBasis('"+page+"', '"+marriage.id+"',"+undefined+");\">"+marriage.name+"</a>"+datetime;
            } else {
                marriageLink = "<a href=\"?page=tree&arg="+marriage.family_id+"&person_id="+marriage.id+"&lang="+urlLang+"&cal="+urlCal+"\" onclick=\"htLoadPage('tree', 'html', '"+marriage.family_id+"&person_id="+marriage.id+"', false); return false;\">"+marriage.name+"</a>"+datetime;
            }

            $("#"+prefix+"-"+id).append("<div id=\""+rel_id+"\" class=\""+marriage_class+"\"><p><b>"+marriage_keyword+"</b> "+marriageLink+".</p>"+msg+"</div>");
           htFillHistorySources(marriage.id, "#"+rel_id, marriage.history, "tree-default-align");

            var showTree = personNameMap.has(marriage.id);
            if (showTree == false) {
                personNameMap.set(marriage.id, marriage.name);
            }
        }
    }
}

function htAppendFamilyChildrenData(prefix, id, familyID, table, page) {
    const urlLang = htSafeParam($('#site_language').val());
    const urlCal = htSafeParam($('#site_calendar').val());
    var children = table.children;
    genealogicalStats.children += children.length;
    for (const i in children) {
        var child = children[i];
        var child_id = prefix+"-children-"+child.id;
        var relationship_id = prefix+"-relationship-"+id+"-";
        if (child.marriage_id != undefined) {
            relationship_id += child.marriage_id;
        }

        var child_class;
        var type = child.type; 
        var child_keyword;
        var msg = "";
        if (type == "theory") {
            child_class = "tree-real-child-text";
            child_keyword = keywords[20];
        } else {
            child_class = "tree-hipothetical-child-text";
            child_keyword = keywords[21];
            msg = "<div class=\"no_personal_events_class\"><p>"+keywords[102]+keywords[96]+keywords[98]+"</p></div>";
        }

        var childLink = "";
        if (child.family_id == undefined || child.family_id.length == 0 || ((child.external_family_file != undefined && child.external_family_file == false) && child.add_link == false)) {
            childLink = child_keyword+" "+child.name;
        } else if (familyID == child.family_id || (child.external_family_file != undefined && child.external_family_file == false)) {
            childLink = "<a href=\"javascript:void(0);\" onclick=\"htScrollTree('#name-"+child.id+"'); htSetCurrentLinkBasis('"+page+"', '"+child.id+"',"+undefined+");\">"+child_keyword+" "+child.name+"</a>";
        } else { 
            childLink = "<a href=\"?page=tree&arg="+child.family_id+"&person_id="+child.id+"&lang="+urlLang+"&cal="+urlCal+"\" onclick=\"htLoadPage('tree', 'html', '"+child.family_id+"&person_id="+child.id+"', false);\">"+child_keyword+" "+child.name+"</a>";
        }

        $("#"+relationship_id).append("<div id=\""+child_id+"\" class=\""+child_class+"\"><p><b>"+childLink+"</b>: </p>"+msg+"</div>");
        $("#"+child_id).append("<div id=\"with-parent-"+child.id+"\" class=\""+child_class+"\"></div>");
        htFillHistorySources("parent-"+child.id, "#with-parent-"+child.id, child.history, "");
        personNameMap.set(child.id, child.name);
    }
}

function htAppendFamilyData(prefix, id, familyID, name, table, page) {
    var history = table.history;
    var parents = table.parents;
    var marriages = table.marriages;

    if (history != undefined) {
        var title;
        var goToTop;
        var personalEvents;
        if ((parents == undefined || marriages == undefined) && (prefix != "tree")) {
            title = keywords[8];
            goToTop ="<a href=\"javascript:void(0);\" onclick=\"htScrollToID('#index_list');\">"+keywords[78]+"</a>";
            personalEvents = "";
        } else {
            title = keywords[9];
            goToTop ="";
            var known = htFamilyTreeData.people.get(id);
            personalEvents = htMountPersonEvents(known ? Object.assign({}, table, { haplogroup: known.haplogroups }) : table);
        }
        var treeLink = (prefix == "tree") ? " (<a href=\"javascript:void(0);\" onclick=\"return htOpenFamilyTree('"+id+"');\">"+keywords[157]+"</a>)" : "";

        $("#"+prefix+"-"+id).append("<h3 id=\"name-"+id+"\" onclick=\"htSetCurrentLinkBasis('"+page+"', '"+id+"',"+undefined+");\">"+title + " : " +name+treeLink+" (<a id=\""+prefix+"_"+id+"link\" href=\"javascript:void(0);\" onclick=\"htCopyLink('"+page+"', '"+id+"', '"+prefix+"_"+id+"link'); return false;\" >"+keywords[26]+"</a>). "+goToTop+"</h3><p>"+personalEvents+"</p>");
    }

    var primary_source = table.primary_source;
    var references = table.references;
    var holy_references = table.holy_references;
    htFillHistorySources(id, "#"+prefix+"-"+id, history, "tree-default-align");

    if (parents) {
        htAppendFamilyParentsData(prefix, id, familyID, table, page);
    }

    if (table.marriages) {
        htAppendFamilyMarriagesData(prefix, id, familyID, table, page);
    }

    if (table.children) {
        htAppendFamilyChildrenData(prefix, id, familyID, table, page);
    }
}

//
//    Family Tree Section
//
// The tree opens on top of the page: the selected person is in the center,
// descendants are on the left and ascendants on the right. Spouses are below
// the person (or above, when the reader selects who is on the top of the couples), and the lines of the children start from their other parent.
// Haplogroups are listed below the name of the people who have them. The arrow
// on the right opens the parents while they are not visible (the parents of a
// spouse are in the tree of the spouse). The arrow on the left brings the person
// into focus with all children. The symbol on the top left opens the details of
// the person. The symbols on the bottom left have the colors of the lines: a
// circle for the mitochondrial DNA and, for men, a letter Y for the Y chromosome.
// People of the same line have the same color. The border is always black: solid
// for real people and dashed for hypothetical people, who have no symbols.

function htTreeRelationIsReal(type) {
    return typeof type === "string" && type.trim() === "theory";
}

// Collect the people and the parent/child relationships of all families of a
// file. When both sides list the same relationship with different types, the
// hypothetical type wins, like in htFamilyPageStats().
function htBuildFamilyTree(families) {
    var tree = { people: new Map(), parents: new Map(), children: new Map(), spouses: new Map(), otherParent: new Map(), adopted: new Set(), marriages: new Map() };
    var references = [];

    var addPerson = function(id, name) {
        if (id && name && !tree.people.has(id)) {
            tree.people.set(id, { id: id, name: name, real: undefined, haplogroups: [], details: null });
        }
    };
    var addRole = function(id, role) {
        if (tree.people.has(id)) {
            tree.people.get(id)[role] = true;
        }
    };
    // Entry where the reader finds a person without an own entry.
    var addPlace = function(id, owner) {
        var known = tree.people.get(id);
        if (known && !known.place) {
            known.place = { file: files.get(owner), personID: owner.id };
        }
    };
    var addLink = function(map, from, to, isReal) {
        if (!map.has(from)) {
            map.set(from, new Map());
        }
        var links = map.get(from);
        links.set(to, isReal && links.get(to) !== false);
    };
    var addRelation = function(parent, child, type) {
        if (!parent || !child || parent === child) {
            return;
        }
        var isReal = htTreeRelationIsReal(type);
        addLink(tree.parents, child, parent, isReal);
        addLink(tree.children, parent, child, isReal);
        references.push([parent, child, isReal]);
    };

    var addSpouses = function(first, second, isReal) {
        if (first && second && first !== second) {
            addLink(tree.spouses, first, second, isReal);
            addLink(tree.spouses, second, first, isReal);
        }
    };
    var couples = [];
    var addCouple = function(first, second, child, type) {
        if (first && second && first !== second && first !== child && second !== child) {
            couples.push([first, second, child, htTreeRelationIsReal(type)], [second, first, child, htTreeRelationIsReal(type)]);
        }
    };

    var people = [];
    var files = new Map();
    var detailNames = ["sex", "gender", "birth", "baptism", "death", "surname", "patronymic"];
    (families || []).forEach(function(family) {
        ((family && family.people) || []).forEach(function(person) {
            if (person && person.id && (person.fullname || person.name)) {
                people.push(person);
                files.set(person, family.treeFile);
                // The same person can have an entry in two files: the first
                // one is from the file on the screen.
                var known = tree.people.get(person.id);
                if (!known) {
                    known = { id: person.id, name: person.fullname || person.name, real: Boolean(person.is_real), haplogroups: person.haplogroup || [],
                              details: {}, place: { file: family.treeFile, personID: person.id } };
                    tree.people.set(person.id, known);
                } else if (!known.haplogroups.length) {
                    known.haplogroups = person.haplogroup || [];
                }
                detailNames.forEach(function(name) {
                    known.details[name] = known.details[name] || person[name];
                });
            }
        });
    });

    people.forEach(function(person) {
        (person.marriages || []).forEach(function(marriage) {
            if (marriage.id) {
                addPerson(marriage.id, marriage.name);
                addPlace(marriage.id, person);
                // The spouse of a man is a wife, also without children.
                var isHusband = htIsMale(tree.people.get(person.id));
                if (isHusband || htIsFemale(tree.people.get(person.id))) {
                    addRole(marriage.id, isHusband ? "isMother" : "isFather");
                }
                addSpouses(person.id, marriage.id, htTreeRelationIsReal(marriage.type));
                // Both spouses can have the entry, and only one of them the date.
                var pair = [person.id, marriage.id].sort().join("|");
                if (htFamilyTreeEventDates(marriage.date_time).length && !tree.marriages.has(pair)) {
                    tree.marriages.set(pair, marriage.date_time);
                }
                references.push([person.id, marriage.id, htTreeRelationIsReal(marriage.type)]);
            }
        });
        (person.parents || []).forEach(function(couple) {
            addPerson(couple.father_id, couple.father_name);
            addPerson(couple.mother_id, couple.mother_name);
            addPlace(couple.father_id, person);
            addPlace(couple.mother_id, person);
            addRole(couple.father_id, "isFather");
            addRole(couple.mother_id, "isMother");
            addRelation(couple.father_id, person.id, couple.type);
            addRelation(couple.mother_id, person.id, couple.type);
            addCouple(couple.father_id, couple.mother_id, person.id, couple.type);
        });
        (person.children || []).forEach(function(child) {
            addPerson(child.id, child.name);
            addPlace(child.id, person);
            // Children without an own entry have their sex in this list.
            if (child.sex && tree.people.has(child.id)) {
                tree.people.get(child.id).sex = child.sex;
            }
            if (child.adopted_child) {
                tree.adopted.add(person.id + "|" + child.id).add(child.marriage_id + "|" + child.id);
            }
            var isFather = htIsMale(tree.people.get(person.id));
            if (isFather || htIsFemale(tree.people.get(person.id))) {
                addRole(person.id, isFather ? "isFather" : "isMother");
                addRole(child.marriage_id, isFather ? "isMother" : "isFather");
            }
            addRelation(person.id, child.id, child.type);
            addRelation(child.marriage_id, child.id, child.type);
            addCouple(person.id, child.marriage_id, child.id, child.type);
        });
    });

    // Two people with a child are shown together even without a marriage entry.
    couples.forEach(function(couple) {
        var known = tree.spouses.get(couple[0]);
        if (!known || !known.has(couple[1])) {
            addSpouses(couple[0], couple[1], couple[3]);
        }
        var key = couple[0] + "|" + couple[2];
        if (!tree.otherParent.has(key)) {
            tree.otherParent.set(key, couple[1]);
        }
    });

    // People without their own entry are real when a proved relationship
    // links them to a real person.
    var proved = new Set();
    references.forEach(function(reference) {
        for (var side = 0; side < 2; side++) {
            var other = tree.people.get(reference[1 - side]);
            if (reference[2] && other && other.real) {
                proved.add(reference[side]);
            }
        }
    });
    tree.people.forEach(function(person, id) {
        if (person.real === undefined) {
            person.real = proved.has(id);
        }
    });

    htDeduceHaplogroups(tree, "mtDNA", htIsFemale, function() { return true; });
    htDeduceHaplogroups(tree, "Y", htIsMale, htIsMale);
    htFindFamilyTreeLines(tree, "mtDNA", htIsFemale, function() { return true; });
    htFindFamilyTreeLines(tree, "Y", htIsMale, htIsMale);
    return tree;
}

// The sex of people without an own entry is known when the list of children has
// it, or when they are the husband, the wife, the father or the mother of somebody. A placeholder used as both has no known sex.
function htIsMale(person) {
    var sex = (person.details && person.details.sex) || person.sex;
    return sex ? /^(male|masculin[oe])$/i.test(sex.trim()) : Boolean(person.isFather && !person.isMother);
}

function htIsFemale(person) {
    var sex = (person.details && person.details.sex) || person.sex;
    return sex ? /^(female|fem[ei]nin[oe])$/i.test(sex.trim()) : Boolean(person.isMother && !person.isFather);
}

// Mitochondrial DNA is the same in the mother and all her children, and the Y
// chromosome in the father and his sons, so one documented haplogroup is also
// the one of the other people of the same line, in both directions. Only proved
// biological relationships are followed, and nothing is deduced when the documented
// haplogroups of a line are different.
function htDeduceHaplogroups(tree, type, isParent, isChild) {
    var links = new Map();
    tree.children.forEach(function(children, parentID) {
        children.forEach(function(isReal, childID) {
            var parent = tree.people.get(parentID);
            var child = tree.people.get(childID);
            if (isReal && parent && child && !tree.adopted.has(parentID + "|" + childID) && isParent(parent) && isChild(child)) {
                [[parentID, childID], [childID, parentID]].forEach(function(link) {
                    links.set(link[0], (links.get(link[0]) || []).concat(link[1]));
                });
            }
        });
    });

    var documented = function(id) {
        return tree.people.get(id).haplogroups.filter(function(haplogroup) {
            return haplogroup.type === type;
        });
    };
    var visited = new Set();
    links.forEach(function(ignore, firstID) {
        if (visited.has(firstID)) {
            return;
        }
        var line = [firstID];
        visited.add(firstID);
        for (var i = 0; i < line.length; i++) {
            links.get(line[i]).forEach(function(id) {
                if (!visited.has(id)) {
                    visited.add(id);
                    line.push(id);
                }
            });
        }

        var known = line.filter(function(id) {
            return documented(id).length > 0;
        });
        var names = new Set();
        known.forEach(function(id) {
            documented(id).forEach(function(haplogroup) {
                names.add(haplogroup.haplogroup);
            });
        });
        if (names.size !== 1) {
            return;
        }
        // Start from the documented people: the others mention the nearest one.
        var origin = new Map(known.map(function(id) {
            return [id, id];
        }));
        origin.forEach(function(originID, id) {
            links.get(id).forEach(function(nextID) {
                if (!origin.has(nextID)) {
                    origin.set(nextID, originID);
                    var person = tree.people.get(nextID);
                    person.haplogroups = person.haplogroups.concat({ type: type, haplogroup: Array.from(names)[0], deducedFrom: tree.people.get(originID).name });
                }
            });
        });
    });
}

// Identify the maternal ("mtDNA") or paternal ("Y") line of each person, used to
// select the colors of the borders. Only proved biological relationships are
// followed: a supposed father never has the color of a supposed son. Nobody is
// followed when there is more than one proved parent of the same sex. People
// with the same haplogroup have the same line, and people with different
// haplogroups never have.
function htFindFamilyTreeLines(tree, type, isParent, isChild) {
    var first = new Map();
    var findFirst = function(id) {
        while (first.has(id)) {
            id = first.get(id);
        }
        return id;
    };
    tree.parents.forEach(function(parents, childID) {
        var child = tree.people.get(childID);
        if (!child || !isChild(child)) {
            return;
        }
        var options = Array.from(parents).filter(function(parent) {
            return parent[1] && tree.people.has(parent[0]) && !tree.adopted.has(parent[0] + "|" + childID) && isParent(tree.people.get(parent[0]));
        });
        if (options.length === 1) {
            var parentLine = findFirst(options[0][0]);
            var childLine = findFirst(childID);
            if (parentLine !== childLine) {
                first.set(childLine, parentLine);
            }
        }
    });

    var haplogroupOf = function(person) {
        return person.haplogroups.filter(function(haplogroup) {
            return haplogroup.type === type;
        }).map(function(haplogroup) {
            return haplogroup.haplogroup;
        }).sort().join(", ");
    };
    var names = new Map();
    tree.people.forEach(function(person, id) {
        var name = haplogroupOf(person);
        if (name) {
            var line = findFirst(id);
            names.set(line, (names.get(line) || new Set()).add(name));
        }
    });
    tree.people.forEach(function(person, id) {
        if (!isParent(person) && !isChild(person)) {
            return;
        }
        var line = findFirst(id);
        var known = names.get(line);
        var name = haplogroupOf(person) || (known && known.size === 1 ? Array.from(known)[0] : "");
        person.lines = person.lines || {};
        person.lines[type] = type + (name ? ":" + name : "|" + line);
    });
}

// Position of a color ("#rrggbb") in the OKLab space, where the distance between
// two colors is the difference that people see.
function htColorToOKLab(color) {
    var rgb = [1, 3, 5].map(function(start) {
        var value = parseInt(color.substring(start, start + 2), 16) / 255;
        return value <= 0.04045 ? value / 12.92 : Math.pow((value + 0.055) / 1.055, 2.4);
    });
    var l = Math.cbrt(0.4122214708 * rgb[0] + 0.5363325363 * rgb[1] + 0.0514459929 * rgb[2]);
    var m = Math.cbrt(0.2119034982 * rgb[0] + 0.6806995451 * rgb[1] + 0.1073969566 * rgb[2]);
    var n = Math.cbrt(0.0883024619 * rgb[0] + 0.2817188376 * rgb[1] + 0.6299787005 * rgb[2]);
    return [0.2104542553 * l + 0.7936177850 * m - 0.0040720468 * n,
            1.9779984951 * l - 2.4285922050 * m + 0.4505937099 * n,
            0.0259040371 * l + 0.7827717662 * m - 0.8086757660 * n];
}

// Smallest distance between a color and the colors of a list.
function htColorDistance(color, others) {
    var first = htColorToOKLab(color);
    return others.reduce(function(smallest, other) {
        var second = htColorToOKLab(other);
        return Math.min(smallest, Math.hypot(first[0] - second[0], first[1] - second[1], first[2] - second[2]));
    }, Infinity);
}

// The palette and, for large trees, more colors that are visible on the boxes,
// which are light also in the dark design.
function htFamilyTreeColorOptions() {
    var ret = htFamilyTreePalette.slice();
    for (var hue = 0; hue < 360; hue += 10) {
        [[90, 30], [90, 42], [80, 55], [80, 68], [40, 38], [40, 55]].forEach(function(tone) {
            var light = tone[1] / 100;
            var range = tone[0] / 100 * Math.min(light, 1 - light);
            var color = "#" + [0, 8, 4].map(function(shift) {
                var position = (shift + hue / 30) % 12;
                var value = light - range * Math.max(-1, Math.min(position - 3, 9 - position, 1));
                return Math.round(value * 255).toString(16).padStart(2, "0");
            }).join("");
            var lightness = htColorToOKLab(color)[0];
            if (lightness > 0.3 && lightness < 0.65) {
                ret.push(color);
            }
        });
    }
    return ret;
}

// Lines that marriages put side by side: those of a person and of their parents
// with those of the spouse and of the parents of the spouse. The same color would
// say that they are relatives (e.g. a woman and the mother of her husband).
function htFamilyTreeInLawLines(tree) {
    var linesOf = function(id) {
        var ret = new Set();
        [id].concat(Array.from((tree.parents.get(id) || new Map()).keys())).forEach(function(personID) {
            var person = tree.people.get(personID);
            Object.values((person && person.lines) || {}).forEach(function(line) {
                ret.add(line);
            });
        });
        return ret;
    };
    var ret = new Map();
    tree.spouses.forEach(function(spouses, id) {
        var own = linesOf(id);
        spouses.forEach(function(ignore, spouseID) {
            linesOf(spouseID).forEach(function(other) {
                own.forEach(function(line) {
                    // Relatives who married have the same line, and the same color.
                    if (line !== other) {
                        ret.set(line, (ret.get(line) || new Set()).add(other));
                        ret.set(other, (ret.get(other) || new Set()).add(line));
                    }
                });
            });
        });
    });
    return ret;
}

// Give a color to the lines of the people on the screen ("visible"), who are
// sorted by their distance to the person in the center. Two different lines on
// the screen must never look the same: a line keeps the color it already has
// only when it is different enough from the others. There are not enough
// different colors for a large tree, so there similar colors are given only to
// lines that are not side by side (see htFamilyTreeInLawLines). "painted" has the
// lines that cannot change, because the reader is already looking at them.
function htSetFamilyTreeColors(tree, visible, painted) {
    tree.colors = tree.colors || new Map();
    tree.inLawLines = tree.inLawLines || htFamilyTreeInLawLines(tree);
    painted = painted || new Set();
    var enough = 0.15;
    var options = htFamilyTreeColorOptions();
    var used = Array.from(painted).map(function(line) {
        return tree.colors.get(line);
    });
    visible.forEach(function(id) {
        var person = tree.people.get(id);
        ["Y", "mtDNA"].forEach(function(type) {
            var line = person.real && person.lines[type];
            if (!line || painted.has(line)) {
                return;
            }
            var color = tree.colors.get(line);
            if (!color || htColorDistance(color, used) < enough) {
                // The most different color on this screen wins. Colors that other
                // lines had before lose points, so that the reader does not
                // relate people of different screens.
                var before = Array.from(tree.colors.values());
                var inLaws = Array.from(tree.inLawLines.get(line) || []).filter(function(other) {
                    return painted.has(other);
                }).map(function(other) {
                    return tree.colors.get(other);
                });
                var best = -1;
                options.forEach(function(option, index) {
                    var distance = htColorDistance(option, used);
                    var isPalette = index < htFamilyTreePalette.length;
                    var score = (distance >= enough) ? 1 + Math.min(distance, 0.3) + Math.min(htColorDistance(option, before), enough) / 3 + (isPalette ? 0.02 : 0) : distance;
                    // The colors of the in-laws are more important than all the others.
                    var inLawDistance = htColorDistance(option, inLaws);
                    score += 2 * Math.min(inLawDistance, 0.25) + (inLawDistance >= enough ? 10 : 0);
                    if (score > best) {
                        best = score;
                        color = option;
                    }
                });
                tree.colors.set(line, color);
            }
            used.push(color);
            painted.add(line);
        });
    });
    return painted;
}

// Paint the boxes on the screen. It runs when the tree opens and when the reader
// opens a branch.
function htPaintFamilyTree(chart, centerID) {
    var boxes = new Map();
    chart.querySelectorAll(".htTreeBox").forEach(function(box) {
        if (box.offsetParent !== null) {
            boxes.set(box.dataset.person, (boxes.get(box.dataset.person) || []).concat(box));
        }
    });
    // A Set also visits what is added during the loop: nearest relatives first.
    var queue = new Set([centerID]);
    queue.forEach(function(id) {
        [htFamilyTreeData.parents, htFamilyTreeData.children, htFamilyTreeData.spouses].forEach(function(links) {
            (links.get(id) || new Map()).forEach(function(ignore, nextID) {
                queue.add(nextID);
            });
        });
    });
    var visible = Array.from(queue).filter(function(id) {
        return boxes.has(id);
    });
    chart.paintedLines = htSetFamilyTreeColors(htFamilyTreeData, visible, chart.paintedLines);
    visible.forEach(function(id) {
        var colors = htFamilyTreeMarkColors(htFamilyTreeData, id);
        boxes.get(id).forEach(function(box) {
            box.querySelectorAll(".htTreeMark").forEach(function(mark) {
                mark.style.color = colors[mark.dataset.line];
            });
        });
    });
}

// Colors of the symbols, or null for hypothetical people. Only men have the Y
// chromosome, so it is undefined when the sex of the person is not known.
function htFamilyTreeMarkColors(tree, id) {
    var person = tree.people.get(id);
    if (!person.real) {
        return null;
    }
    return { Y: tree.colors.get(person.lines.Y), mtDNA: tree.colors.get(person.lines.mtDNA) };
}

// Symbol of a line: a circle for the mitochondrial DNA, a letter for the Y
// chromosome. htPaintFamilyTree() gives the color.
function htFamilyTreeMark(type) {
    var mark = document.createElement("span");
    mark.className = "htTreeMark " + (type === "Y" ? "htTreeMarkY" : "htTreeMarkDNA");
    mark.dataset.line = type;
    mark.textContent = (type === "Y") ? "Y" : "";
    mark.setAttribute("role", "img");
    mark.setAttribute("aria-label", keywords[type === "Y" ? 165 : 163]);
    return mark;
}

function htFamilyTreeSpouses(tree, id) {
    return Array.from(tree.spouses.get(id) || []).filter(function(spouse) {
        return tree.people.has(spouse[0]);
    }).map(function(spouse) {
        var person = tree.people.get(spouse[0]);
        return { id: spouse[0], name: person.name, real: person.real, haplogroups: person.haplogroups, realRelation: spouse[1] };
    });
}

// Mount the branches of a person following "children" or "parents". The path
// stops wrong data (e.g. a person listed as their own ancestor) from looping.
function htFamilyTreeBranch(tree, id, direction, path) {
    var ret = [];
    var links = tree[direction].get(id);
    if (!links) {
        return ret;
    }
    var currentPath = (path || []).concat(id);
    links.forEach(function(isReal, nextID) {
        var person = tree.people.get(nextID);
        if (!person || currentPath.indexOf(nextID) >= 0) {
            return;
        }
        ret.push({ id: nextID, name: person.name, real: person.real, haplogroups: person.haplogroups, realRelation: isReal,
                   otherParent: (direction === "children") ? tree.otherParent.get(id + "|" + nextID) : undefined,
                   spouses: (direction === "children") ? htFamilyTreeSpouses(tree, nextID) : [],
                   branches: htFamilyTreeBranch(tree, nextID, direction, currentPath) });
    });
    if (direction === "children") {
        // Children of the same couple stay together, in the order of the spouses.
        var order = Array.from((tree.spouses.get(id) || new Map()).keys());
        ret.sort(function(a, b) {
            return order.indexOf(a.otherParent) - order.indexOf(b.otherParent);
        });
    }
    return ret;
}

// Number of boxes stacked on one side when it shows "depth" generations.
function htFamilyTreeRows(branches, depth) {
    return branches.reduce(function(total, node) {
        var rows = (depth > 1 && node.branches.length) ? htFamilyTreeRows(node.branches, depth - 1) : 1;
        return total + Math.max(rows, 1 + node.spouses.length);
    }, 0);
}

// Generations shown when the tree opens: what fits in the available columns
// without making a side too tall. The others are opened by the reader.
function htFamilyTreeDepth(branches, maxDepth, maxRows) {
    var depth = 1;
    while (depth < maxDepth && htFamilyTreeRows(branches, depth + 1) <= maxRows) {
        depth++;
    }
    return depth;
}

// Dates of an event: a person has a list of versions, a marriage only one.
function htFamilyTreeEventDates(event) {
    return [].concat(event || []).map(function(data) {
        return (data.date || data.date_time || [])[0];
    }).filter(Boolean);
}

// The sources are not shown, so a date given by two of them appears once.
function htFamilyTreeDateText(event) {
    var localLang = $("#site_language").val();
    var localCalendar = $("#site_calendar").val();
    var dates = new Set(htFamilyTreeEventDates(event).map(function(date) {
        return htMountSpecificDate(date, localLang, localCalendar);
    }).filter(Boolean));
    return Array.from(dates).join(" " + keywords[91] + " ");
}

// Visible only while the option with the dates is selected.
function htFamilyTreeDateLine(label, text) {
    var line = document.createElement("span");
    line.className = "htTreeDate";
    line.innerHTML = "<b>" + label + "</b> " + text;
    return line;
}

// Known dates of a person, the same that are in the details of the person. A
// hypothetical person has no dates there.
function htFamilyTreeDates(person) {
    if (!person || !person.real || !person.details) {
        return [];
    }
    return [["birth", 92], ["baptism", 93], ["death", 94]].map(function(event) {
        return { label: keywords[event[1]], text: htFamilyTreeDateText(person.details[event[0]]) };
    }).filter(function(event) {
        return event.text !== "";
    });
}

function htFamilyTreeBox(person) {
    var box = document.createElement("div");
    box.className = "htTreeBox " + (person.real ? "htTreeReal" : "htTreeNotReal");
    box.dataset.person = person.id;
    // Used while the option with the colors of men and women is selected.
    var known = htFamilyTreeData.people.get(person.id);
    if (htIsMale(known)) {
        box.classList.add("htTreeMale");
    } else if (htIsFemale(known)) {
        box.classList.add("htTreeFemale");
    }
    var label = document.createElement("span");
    label.className = "htTreeName";
    label.innerHTML = person.name;
    var info = document.createElement("button");
    info.type = "button";
    info.className = "htTreeInfoButton";
    info.textContent = "\u2139\uFE0E";
    info.setAttribute("aria-label", keywords[161] + ": " + label.textContent);
    info.addEventListener("click", function() {
        htOpenFamilyTreeInfo(person.id);
    });
    box.appendChild(info);
    box.appendChild(label);
    person.haplogroups.forEach(function(haplogroup) {
        var line = document.createElement("span");
        line.className = "htTreeHaplogroup";
        line.textContent = haplogroup.type + ": " + haplogroup.haplogroup;
        box.appendChild(line);
    });
    htFamilyTreeDates(known).forEach(function(event) {
        box.appendChild(htFamilyTreeDateLine(event.label, event.text));
    });
    if (person.real) {
        var marks = document.createElement("span");
        marks.className = "htTreeMarks";
        marks.appendChild(htFamilyTreeMark("mtDNA"));
        if (htIsMale(known)) {
            marks.appendChild(htFamilyTreeMark("Y"));
        }
        box.appendChild(marks);
    }
    return box;
}

// How the reader wants to see the couples: "lineage" (the person who follows the
// lineage is above the spouses), "women" or "men" (always on the top).
function htFamilyTreeOrder() {
    var select = document.querySelector("#htFamilyTree #htTreeOrder");
    return (select && select.value) || "lineage";
}

// People whose sex is not known stay below the one who has to be on the top.
function htFamilyTreeIsOnTop(order, person, spouse) {
    var isSelected = { women: htIsFemale, men: htIsMale }[order];
    return Boolean(isSelected) && isSelected(person) && !isSelected(spouse);
}

// The parents of a person are not in the same box group of a couple: move only
// the ones that have to be above their spouse.
function htFamilyTreeParentsOrder(tree, ids, order) {
    return ids.reduce(function(ret, id) {
        var position = ret.findIndex(function(other) {
            return (tree.spouses.get(id) || new Map()).has(other) && htFamilyTreeIsOnTop(order, tree.people.get(id), tree.people.get(other));
        });
        ret.splice((position < 0) ? ret.length : position, 0, id);
        return ret;
    }, []);
}

function htArrangeFamilyTreeCouple(couple) {
    var order = htFamilyTreeOrder();
    var people = htFamilyTreeData.people;
    var above = [];
    var below = [];
    couple.treeOrigins.forEach(function(spouseBox, spouseID) {
        // The date of the marriage is always between the boxes.
        var date = spouseBox.treeMarriage || [];
        if (htFamilyTreeIsOnTop(order, people.get(spouseID), people.get(couple.treeBox.dataset.person))) {
            above = above.concat(spouseBox, date);
        } else {
            below = below.concat(date, spouseBox);
        }
    });
    couple.replaceChildren(...above, couple.treeBox, ...below);
}

function htArrangeFamilyTreeParents(group) {
    var ids = group.treeParents.map(function(item) {
        return item.treeTo.dataset.person;
    });
    group.replaceChildren(...htFamilyTreeParentsOrder(htFamilyTreeData, ids, htFamilyTreeOrder()).map(function(id) {
        return group.treeParents[ids.indexOf(id)];
    }));
}

// Box of a person with the boxes of the spouses.
function htFamilyTreeCouple(box, spouses) {
    var couple = document.createElement("div");
    couple.className = "htTreeCouple";
    couple.treeBox = box;
    couple.treeOrigins = new Map();
    spouses.forEach(function(spouse) {
        var spouseBox = htFamilyTreeBox(spouse);
        spouseBox.classList.add("htTreeSpouse");
        spouseBox.dataset.proved = spouse.realRelation;
        // The tree shows the ascendants of the person, not of the spouse.
        if (htFamilyTreeData.parents.has(spouse.id)) {
            htAddFamilyTreeArrow(spouseBox, false, function() {
                htFocusFamilyTree(spouse.id);
            });
        }
        couple.treeOrigins.set(spouse.id, spouseBox);
        var marriage = htFamilyTreeDateText(htFamilyTreeData.marriages.get([box.dataset.person, spouse.id].sort().join("|")));
        if (marriage) {
            var line = htFamilyTreeDateLine(keywords[173], marriage);
            line.classList.add("htTreeMarriage");
            spouseBox.treeMarriage = line;
        }
    });
    htArrangeFamilyTreeCouple(couple);
    return couple;
}

function htAddFamilyTreeArrow(box, isLeft, onClick) {
    var button = document.createElement("button");
    button.type = "button";
    button.className = "htTreeArrow " + (isLeft ? "htTreeArrowLeft" : "htTreeArrowRight");
    button.textContent = isLeft ? "\u2190" : "\u2192";
    button.setAttribute("aria-label", keywords[isLeft ? 159 : 160] + ": " + box.querySelector(".htTreeName").textContent);
    button.addEventListener("click", onClick);
    box.appendChild(button);
}

// Make another person the center of the tree.
function htFocusFamilyTree(personID) {
    htCloseFamilyTree();
    htShowFamilyTree(personID);
}

// Arrow on the left side: it shows only the children of the person, or of the
// couple when it is in the box of a spouse, and hides the other people on the left
// of the box. The ascendants, and the people between them and the center of the
// tree, are always kept: only an arrow on the right side changes the ascendants.
function htAddFamilyTreeChildren(box, generation, show) {
    htAddFamilyTreeArrow(box, true, function(event) {
        var chart = box.closest(".htTreeChart");
        chart.querySelectorAll(".htTreeCouple").forEach(function(couple) {
            if (couple.treeChildren && couple.treeGeneration <= generation) {
                htFilterFamilyTreeChildren(couple.treeChildren, []);
            }
            // Brothers and sisters opened from the arrow of an ascendant.
            var column = couple.parentElement;
            if (column.classList.contains("htTreeColumn") && couple.treeGeneration < generation) {
                htFilterFamilyTreeChildren(column, []);
            }
        });
        show();
        htSelectFamilyTreeArrow(chart, event.currentTarget);
        htPaintFamilyTree(chart, chart.dataset.center);
        htCentralizeFamilyTree(box);
        box.closest(".htTreeScroll").focus({ preventScroll: true });
    });
}

// The last selected arrow has nothing else to show, so it is hidden.
function htSelectFamilyTreeArrow(chart, arrow) {
    chart.querySelectorAll(".htTreeArrowLeft[hidden]").forEach(function(other) {
        other.hidden = false;
    });
    if (arrow) {
        arrow.hidden = true;
    }
}

// Show only these children. The side of the center is never hidden, because it
// keeps the center in its place.
function htFilterFamilyTreeChildren(group, ids) {
    group.querySelectorAll(":scope > .htTreeNode").forEach(function(item) {
        item.hidden = ids.indexOf(item.treeTo.dataset.person) < 0;
    });
    if (!group.classList.contains("htTreeColumn") && !group.classList.contains("htTreeDescendants")) {
        group.hidden = ids.length === 0;
    }
}

// Children of a person or, with the second parameter, of a couple.
function htFamilyTreeChildrenIDs(personID, spouseID) {
    var children = htFamilyTreeData.children;
    return Array.from((children.get(personID) || new Map()).keys()).filter(function(id) {
        return id !== personID && htFamilyTreeData.people.has(id) &&
               (spouseID === undefined || (children.has(spouseID) && children.get(spouseID).has(id)));
    });
}

// Arrows of a person and of the spouses, to show the children in this group.
function htAddFamilyTreeCoupleArrows(couple, group) {
    var box = couple.treeBox;
    var personID = box.dataset.person;
    couple.treeChildren = group;
    var addArrow = function(target, ids) {
        if (ids.length) {
            htAddFamilyTreeChildren(target, couple.treeGeneration, function() {
                htFilterFamilyTreeChildren(group, ids);
            });
        }
    };
    addArrow(box, htFamilyTreeChildrenIDs(personID));
    couple.treeOrigins.forEach(function(spouseBox, spouseID) {
        addArrow(spouseBox, htFamilyTreeChildrenIDs(personID, spouseID));
    });
}

// Arrow of an ascendant: the other children are shown below the child that is
// already in the tree.
function htAddFamilyTreeSiblings(box, generation, column) {
    var personID = box.dataset.person;
    var ids = htFamilyTreeChildrenIDs(personID).filter(function(id) {
        return id !== column.firstChild.treeBox.dataset.person;
    });
    if (!ids.length) {
        return;
    }
    htAddFamilyTreeChildren(box, generation, function() {
        var shown = Array.from(column.querySelectorAll(":scope > .htTreeNode")).map(function(item) {
            return item.treeTo.dataset.person;
        });
        var missing = htFamilyTreeBranch(htFamilyTreeData, personID, "children").filter(function(node) {
            return ids.indexOf(node.id) >= 0 && shown.indexOf(node.id) < 0;
        });
        var parentBoxes = Array.from(box.closest(".htTreeGroup").children).map(function(item) {
            return item.treeTo;
        });
        htAddFamilyTreeNodes(column, missing, "children", 1, generation - 1, function(node, item) {
            item.treeFrom = box;
            item.treeOther = parentBoxes.find(function(parentBox) {
                return parentBox.dataset.person === node.otherParent;
            });
            // The other parent is not in the tree.
            if (!item.treeOther && htFamilyTreeData.people.has(node.otherParent)) {
                htAddFamilyTreeArrow(item.treeTo, false, function() {
                    htFocusFamilyTree(node.id);
                });
            }
        });
        htFilterFamilyTreeChildren(column, ids);
    });
}

// Arrow on the right side, removed when the parents are visible.
function htAddFamilyTreeParents(box, next) {
    htAddFamilyTreeArrow(box, false, function(event) {
        // Keep the selected box in the same place of the screen.
        var scroll = box.closest(".htTreeScroll");
        var before = box.getBoundingClientRect();
        next.hidden = false;
        htPaintFamilyTree(box.closest(".htTreeChart"), box.closest(".htTreeChart").dataset.center);
        event.currentTarget.remove();
        var after = box.getBoundingClientRect();
        scroll.scrollLeft += after.left - before.left;
        scroll.scrollTop += after.top - before.top;
        htDrawFamilyTreeLines();
        scroll.focus({ preventScroll: true });
    });
}

function htCentralizeFamilyTree(box) {
    var scroll = box.closest(".htTreeScroll");
    var view = scroll.getBoundingClientRect();
    var rect = box.getBoundingClientRect();
    scroll.scrollLeft += rect.left + rect.width / 2 - view.left - scroll.clientWidth / 2;
    scroll.scrollTop += rect.top + rect.height / 2 - view.top - scroll.clientHeight / 2;
    htDrawFamilyTreeLines();
}

function htFamilyTreeGroup(branches, direction, depth, parentCouple) {
    var group = document.createElement("div");
    group.className = "htTreeGroup";
    var generation = parentCouple.treeGeneration + ((direction === "children") ? -1 : 1);
    htAddFamilyTreeNodes(group, branches, direction, depth, generation, function(node, item) {
        item.treeFrom = parentCouple.treeOrigins.get(node.otherParent) || parentCouple.treeBox;
        if (direction === "parents") {
            htAddFamilyTreeSiblings(item.treeTo, generation, parentCouple.parentElement);
        }
    });
    if (direction === "parents") {
        group.treeParents = Array.from(group.children);
        htArrangeFamilyTreeParents(group);
    }
    return group;
}

// Column with a couple, that can receive the brothers and sisters of the person.
function htFamilyTreeColumn(couple) {
    var column = document.createElement("div");
    column.className = "htTreeColumn";
    column.appendChild(couple);
    return column;
}

// "connect" selects the boxes connected by the line of each person. The center of
// the tree is the generation 0, and the descendants have negative numbers.
function htAddFamilyTreeNodes(group, branches, direction, depth, generation, connect) {
    branches.forEach(function(node) {
        var item = document.createElement("div");
        item.className = "htTreeNode";
        item.dataset.proved = node.realRelation;
        var box = htFamilyTreeBox(node);
        var couple = htFamilyTreeCouple(box, node.spouses);
        couple.treeGeneration = generation;
        var main = (direction === "parents") ? htFamilyTreeColumn(couple) : couple;
        item.appendChild(main);
        item.treeTo = box;
        connect(node, item);

        var next;
        if (node.branches.length) {
            next = htFamilyTreeGroup(node.branches, direction, depth - 1, couple);
            next.hidden = depth <= 1;
            if (next.hidden && direction === "parents") {
                htAddFamilyTreeParents(box, next);
            }
            // Descendants grow to the left, ascendants to the right.
            if (direction === "children") {
                item.insertBefore(next, main);
                htAddFamilyTreeCoupleArrows(couple, next);
            } else {
                item.appendChild(next);
            }
        }
        group.appendChild(item);
    });
}

function htDrawFamilyTreeLines() {
    var chart = document.querySelector("#htFamilyTree .htTreeChart");
    if (!chart) {
        return;
    }
    var svg = chart.querySelector("svg");
    var origin = chart.getBoundingClientRect();
    svg.setAttribute("width", origin.width);
    svg.setAttribute("height", origin.height);
    svg.replaceChildren();

    var addLine = function(path, isProved) {
        var line = document.createElementNS("http://www.w3.org/2000/svg", "path");
        line.setAttribute("d", path);
        if (!isProved) {
            line.setAttribute("class", "htTreeHypothetical");
        }
        svg.appendChild(line);
    };

    chart.querySelectorAll(".htTreeNode").forEach(function(item) {
        if (item.offsetParent === null) {
            return;
        }
        var to = item.treeTo.getBoundingClientRect();
        [item.treeFrom, item.treeOther].forEach(function(parentBox) {
            if (!parentBox) {
                return;
            }
            var from = parentBox.getBoundingClientRect();
            var toLeft = to.left < from.left;
            var x1 = (toLeft ? from.left : from.right) - origin.left;
            var x2 = (toLeft ? to.right : to.left) - origin.left;
            var y1 = from.top + from.height / 2 - origin.top;
            var y2 = to.top + to.height / 2 - origin.top;
            var middle = (x1 + x2) / 2;
            addLine("M" + x1 + " " + y1 + " C" + middle + " " + y1 + " " + middle + " " + y2 + " " + x2 + " " + y2, item.dataset.proved === "true");
        });
    });

    // Marriages: from the person down (or up) to each spouse, on the free side of the boxes.
    chart.querySelectorAll(".htTreeSpouse").forEach(function(spouse) {
        if (spouse.offsetParent === null) {
            return;
        }
        var person = spouse.parentElement.treeBox.getBoundingClientRect();
        var box = spouse.getBoundingClientRect();
        var x = (person.right + box.right) / 2 - origin.left;
        addLine("M" + x + " " + ((box.top < person.top ? person.top : person.bottom) - origin.top) + " V" + (box.top + box.height / 2 - origin.top) + " H" + (box.right - origin.left), spouse.dataset.proved === "true");
    });
}

// Move the tree by dragging it with the mouse. Touch screens already move it
// with the finger, using the scroll of the browser.
function htEnableFamilyTreeDrag(scroll) {
    var start = null;
    scroll.addEventListener("pointerdown", function(event) {
        // The scroll bars belong to the scroll element, the tree does not.
        if (event.pointerType !== "mouse" || event.button !== 0 || event.target === scroll) {
            return;
        }
        start = { x: event.clientX, y: event.clientY, left: scroll.scrollLeft, top: scroll.scrollTop, moving: false };
    });
    scroll.addEventListener("pointermove", function(event) {
        if (!start) {
            return;
        }
        if (!(event.buttons & 1)) {
            start = null;
            scroll.classList.remove("htTreeMoving");
            return;
        }
        var x = event.clientX - start.x;
        var y = event.clientY - start.y;
        // A small movement is still a click on a button of the tree.
        if (!start.moving && Math.abs(x) + Math.abs(y) < 5) {
            return;
        }
        if (!start.moving) {
            start.moving = true;
            scroll.setPointerCapture(event.pointerId);
            scroll.classList.add("htTreeMoving");
        }
        scroll.scrollLeft = start.left - x;
        scroll.scrollTop = start.top - y;
    });
    ["pointerup", "pointercancel"].forEach(function(name) {
        scroll.addEventListener(name, function() {
            start = null;
            scroll.classList.remove("htTreeMoving");
        });
    });
}

// The sides of the tree can have very different heights, so a corner can be
// empty. Do not let the screen (mouse, scroll bars, wheel) leave the tree. The
// lines are part of it: they are the way to a person far from the others.
function htKeepFamilyTreeVisible(scroll) {
    var last = { left: scroll.scrollLeft, top: scroll.scrollTop };
    var hasTree = function(left, top) {
        var view = scroll.getBoundingClientRect();
        var moveX = left - scroll.scrollLeft;
        var moveY = top - scroll.scrollTop;
        return Array.from(scroll.querySelectorAll(".htTreeBox, path")).some(function(item) {
            var rect = item.getBoundingClientRect();
            return rect.width > 0 &&
                   rect.right - moveX > view.left + 20 && rect.left - moveX < view.left + scroll.clientWidth - 20 &&
                   rect.bottom - moveY > view.top + 20 && rect.top - moveY < view.top + scroll.clientHeight - 20;
        });
    };
    return function() {
        var options = [[scroll.scrollLeft, scroll.scrollTop], [scroll.scrollLeft, last.top], [last.left, scroll.scrollTop], [last.left, last.top]];
        var allowed = options.find(function(option) {
            return hasTree(option[0], option[1]);
        });
        if (allowed) {
            scroll.scrollLeft = allowed[0];
            scroll.scrollTop = allowed[1];
        }
        last = { left: scroll.scrollLeft, top: scroll.scrollTop };
    };
}

function htCloseFamilyTree() {
    var dialog = document.getElementById("htFamilyTree");
    if (dialog) {
        dialog.close();
        // The close event is asynchronous: remove it now, so that another
        // tree can be opened immediately.
        dialog.remove();
    }
    return false;
}

// What the person inherited from each parent, with the known haplogroups.
function htMountInheritedDNA(person) {
    var mountLine = function(type, label, text) {
        var names = person.haplogroups.filter(function(haplogroup) {
            return haplogroup.type === type;
        }).map(function(haplogroup) {
            return haplogroup.haplogroup;
        });
        return "<p><b>" + keywords[label] + (names.length ? " (" + names.join(", ") + ")" : "") + "</b>: " + keywords[text] + "</p>";
    };
    return "<div class=\"htTreeDNA\">" + mountLine("mtDNA", 163, 164) + (htIsMale(person) ? mountLine("Y", 165, 166) : "") +
        "<p>" + keywords[167] + "</p></div>";
}

// Details of a person, on top of the tree.
function htOpenFamilyTreeInfo(personID) {
    var person = htFamilyTreeData.people.get(personID);
    var tree = document.getElementById("htFamilyTree");
    if (!person || !tree) {
        return false;
    }

    // Without an own entry there is nothing to say about the existence of the person.
    var details = Object.assign({}, person.details, { is_real: person.real || !person.details, haplogroup: person.haplogroups });
    var info = document.createElement("dialog");
    info.id = "htFamilyTreeInfo";
    info.setAttribute("aria-labelledby", "htFamilyTreeInfoTitle");
    info.innerHTML = "<div class=\"htTreeInfo\"><b id=\"htFamilyTreeInfoTitle\">" + person.name + "</b>" +
        htMountPersonEvents(details) + htMountInheritedDNA(person) +
        "<div class=\"htTreeInfoLinks\"><a href=\"javascript:void(0);\">" + keywords[162] + "</a><a href=\"javascript:void(0);\">" + keywords[158] + "</a></div></div>";
    // The sources open on the page, that is behind the tree: show only their names.
    info.querySelectorAll(".personal_events_class a").forEach(function(link) {
        link.replaceWith(...link.childNodes);
    });

    var closeInfo = function() {
        info.close();
        info.remove();
    };
    var links = info.querySelectorAll(".htTreeInfoLinks a");
    links[0].addEventListener("click", function(event) {
        event.preventDefault();
        htGoToFamilyTreePerson(person);
    });
    links[1].addEventListener("click", function(event) {
        event.preventDefault();
        closeInfo();
    });
    var isOutside = function(event) {
        var rect = info.getBoundingClientRect();
        return event.target === info && (event.clientX < rect.left || event.clientX > rect.right || event.clientY < rect.top || event.clientY > rect.bottom);
    };
    // A text selection that ends outside the box does not close it.
    var pressedOutside = false;
    info.addEventListener("pointerdown", function(event) {
        pressedOutside = isOutside(event);
    });
    info.addEventListener("click", function(event) {
        if (pressedOutside && isOutside(event)) {
            closeInfo();
        }
    });
    info.addEventListener("close", function() {
        info.remove();
    });
    tree.appendChild(info);
    info.showModal();
    return false;
}

// Close the tree and show the person on the page. People without an own entry
// are in the entry of a relative.
function htGoToFamilyTreePerson(person) {
    var place = person.place;
    htCloseFamilyTree();
    if (place.file) {
        htLoadPage("tree", "html", place.file + "&person_id=" + place.personID, false);
        return;
    }

    var owner = $("#name-" + place.personID);
    var family = owner.closest("[id^='paper-family-']");
    if (family.length) {
        htShowFamily(family.attr("id").replace("paper-family-", ""));
    }
    htSetCurrentLinkBasis(htFamilyTreeSource.page, place.personID);
    var target = owner;
    if (place.personID !== person.id) {
        var ids = ["tree-children-" + person.id, "tree-relationship-" + place.personID + "-" + person.id];
        var mention = $("#tree-" + place.personID).find("[id]").filter(function() {
            return ids.indexOf(this.id) >= 0;
        }).first();
        target = mention.length ? mention : owner;
    }
    if (target.length) {
        $("html, body").scrollTop(target.offset().top);
    }
}

// Files with people of these families that were not loaded yet. A person can
// have the parents in one file and the children in another one.
function htFamilyTreeLinkedFiles(families, loaded) {
    var files = new Set();
    var addFile = function(id, isExternal) {
        if (isExternal === true && /^[0-9a-f-]{36}$/.test(id) && loaded.indexOf(id) < 0) {
            files.add(id);
        }
    };
    families.forEach(function(family) {
        (family.people || []).forEach(function(person) {
            (person.parents || []).forEach(function(couple) {
                addFile(couple.father_family, couple.father_external_family_file);
                addFile(couple.mother_family, couple.mother_external_family_file);
            });
            (person.marriages || []).concat(person.children || []).forEach(function(link) {
                addFile(link.family_id, link.external_family_file);
            });
        });
    });
    return Array.from(files);
}

// Load the linked files, and the files linked by them. A file that cannot be
// loaded does not stop the others, but it is requested again by the next tree.
function htLoadFamilyTreeFiles(families, loaded) {
    var files = htFamilyTreeLinkedFiles(families, loaded);
    if (!files.length) {
        return Promise.resolve({ families: families, complete: true });
    }
    var complete = true;
    return Promise.all(files.map(function(id) {
        return Promise.resolve($.ajax({
            type: 'GET',
            url: htLoadPageMountURL(id, "", ""),
            data: 'nocache='+Date.now(),
            dataType: 'json',
            timeout: 15000
        })).then(function(data) {
            return (data.families || []).filter(Boolean).map(function(family) {
                family.treeFile = id;
                return family;
            });
        }).catch(function() {
            complete = false;
            return [];
        });
    })).then(function(results) {
        return htLoadFamilyTreeFiles(families.concat(...results), loaded.concat(files));
    }).then(function(result) {
        return { families: result.families, complete: result.complete && complete };
    });
}

function htOpenFamilyTree(personID) {
    var source = htFamilyTreeSource;
    if (source.complete) {
        return htShowFamilyTree(personID);
    }

    // When people click again while the files are loading, the last one opens.
    source.personID = personID;
    if (source.loading) {
        return false;
    }
    source.loading = true;
    $("#loading_msg").show();
    htLoadFamilyTreeFiles(source.families, [source.page]).then(function(result) {
        $("#loading_msg").hide();
        source.loading = false;
        // The reader can be on another page now.
        if (htFamilyTreeSource !== source) {
            return;
        }
        htFamilyTreeData = htBuildFamilyTree(result.families);
        source.complete = result.complete;
        htShowFamilyTree(source.personID);
    });
    return false;
}

// Token of the viewer (src/viewer), or an empty string in a normal browser,
// where /api/options does not exist.
function htViewerToken() {
    try {
        return window.__ht_token || sessionStorage.getItem("__ht_token") || "";
    } catch (e) {
    }
    return "";
}

// The viewer uses another port on each run, so its local storage starts empty:
// the choices are also in the viewer options (src/viewer/main.go), that are read
// once for each page.
var htFamilyTreeOptionsLoaded = new Set();

// Field of the family tree whose choice is stored: a checkbox ("yes" or "no") or
// a select, that has "values". "option" has its id (also the class of the tree
// while a checkbox is selected), the keys of the choice in the browser (pref) and
// in the viewer (viewer), the value of the first visit (value) and, optionally,
// what to do after a change (onChange).
function htEnableFamilyTreeOption(dialog, option) {
    var field = dialog.querySelector("#" + option.id);
    var selected = function() {
        return option.values ? field.value : (field.checked ? "yes" : "no");
    };
    var show = function(value) {
        if (option.values) {
            field.value = value;
        } else {
            field.checked = value === "yes";
            dialog.classList.toggle(option.id, field.checked);
        }
    };
    var stored = function() {
        var value = htPrefsRead(option.pref);
        return ((option.values || ["yes", "no"]).indexOf(value) >= 0) ? value : option.value;
    };
    var update = function(value) {
        show(value);
        if (option.onChange) {
            option.onChange();
        }
    };
    show(stored());

    var token = htViewerToken();
    if (token && !htFamilyTreeOptionsLoaded.has(option.id)) {
        window.fetch("/api/options", { cache: "no-store", headers: { "X-HT-Token": token } }).then(function(response) {
            return response.json();
        }).then(function(options) {
            // A choice made while the options were loading is newer.
            if (!htFamilyTreeOptionsLoaded.has(option.id)) {
                htFamilyTreeOptionsLoaded.add(option.id);
                if (options[option.viewer]) {
                    htPrefsWrite(option.pref, options[option.viewer]);
                }
            }
            if (dialog.isConnected && selected() !== stored()) {
                update(stored());
            }
        }).catch(function() {});
    }

    field.addEventListener("change", function() {
        var value = selected();
        htFamilyTreeOptionsLoaded.add(option.id);
        htPrefsWrite(option.pref, value);
        update(value);
        var currentToken = htViewerToken();
        if (currentToken) {
            window.fetch("/api/options", {
                method: "POST",
                headers: { "Content-Type": "application/x-www-form-urlencoded", "X-HT-Token": currentToken },
                body: option.viewer + "=" + value
            }).catch(function() {});
        }
    });
}

function htShowFamilyTree(personID) {
    var person = htFamilyTreeData.people.get(personID);
    if (!person) {
        return false;
    }

    var dialog = document.createElement("dialog");
    dialog.id = "htFamilyTree";
    dialog.setAttribute("aria-labelledby", "htFamilyTreeTitle");
    dialog.innerHTML = "<div class=\"htTreeHeader\"><b id=\"htFamilyTreeTitle\">" + keywords[157] + ": " + person.name + "</b>" +
        "<a href=\"javascript:void(0);\" onclick=\"return htCloseFamilyTree();\">" + keywords[158] + "</a></div>" +
        "<div class=\"htTreeLegend\"><label>" + keywords[174] + " <select id=\"htTreeOrder\"><option value=\"lineage\">" + keywords[175] + "</option>" +
        "<option value=\"women\">" + keywords[176] + "</option><option value=\"men\">" + keywords[177] + "</option></select></label>" +
        "<div class=\"htTreeHint\">" + keywords[171] + "</div><span class=\"htTreeReal\">" + keywords[151] + "</span><span class=\"htTreeNotReal\">" + keywords[152] + "</span>" +
        "<span class=\"htTreeLegendLine\">" + keywords[153] + "</span><span class=\"htTreeLegendLine htTreeHypothetical\">" + keywords[154] + "</span>" +
        "<span class=\"htTreeLegendMark\"><i class=\"htTreeMark htTreeMarkDNA\"></i> " + keywords[163] + "</span>" +
        "<span class=\"htTreeLegendMark\"><i class=\"htTreeMark htTreeMarkY\" aria-hidden=\"true\">Y</i> " + keywords[165] + "</span>" +
        "<label><input type=\"checkbox\" id=\"htTreeSexColors\"> " + keywords[170] + "</label>" +
        "<label><input type=\"checkbox\" id=\"htTreeShowDates\"> " + keywords[172] + "</label>" +
        "<details class=\"htTreeExplanation\"><summary>" + keywords[178] + "</summary>" + keywords[169] + "</details></div>" +
        "<div class=\"htTreeSides\"><b>\u2190 " + keywords[159] + "</b><b>" + keywords[160] + " \u2192</b></div>" +
        "<div class=\"htTreeScroll\" tabindex=\"0\"><div class=\"htTreeChart\"><svg aria-hidden=\"true\"></svg></div></div>";
    document.body.appendChild(dialog);
    // The explanation starts closed on small screens (also a phone on its side),
    // where the tree needs the space.
    dialog.querySelector(".htTreeExplanation").open = window.matchMedia("(min-width: 601px) and (min-height: 501px)").matches;
    // Men in light blue and women in light red.
    htEnableFamilyTreeOption(dialog, { id: "htTreeSexColors", pref: htPrefsKeys.treeSexColors, viewer: "tree_sex_colors", value: "yes" });
    dialog.showModal();

    var scroll = dialog.querySelector(".htTreeScroll");
    var chart = dialog.querySelector(".htTreeChart");
    // Before the boxes, because they use it. The branches opened by the reader stay
    // open after a change.
    htEnableFamilyTreeOption(dialog, { id: "htTreeOrder", pref: htPrefsKeys.treeOrder, viewer: "tree_order", values: ["lineage", "women", "men"], value: "lineage", onChange: function() {
        chart.querySelectorAll(".htTreeCouple").forEach(htArrangeFamilyTreeCouple);
        chart.querySelectorAll(".htTreeGroup").forEach(function(group) {
            if (group.treeParents) {
                htArrangeFamilyTreeParents(group);
            }
        });
        alignCouple();
        htCentralizeFamilyTree(center);
    } });
    var center = htFamilyTreeBox(person);
    center.classList.add("htTreeCenter");
    var couple = htFamilyTreeCouple(center, htFamilyTreeSpouses(htFamilyTreeData, personID));
    couple.classList.add("htTreeCenterCouple");
    couple.treeGeneration = 0;
    var column = htFamilyTreeColumn(couple);
    chart.appendChild(column);
    // The same space on both sides keeps the person, not the couple, in the center.
    var alignCouple = function() {
        couple.style.paddingTop = couple.style.paddingBottom = "";
        var all = couple.getBoundingClientRect();
        var box = center.getBoundingClientRect();
        var difference = (all.bottom - box.bottom) - (box.top - all.top);
        couple.style.paddingTop = Math.max(0, difference) + "px";
        couple.style.paddingBottom = Math.max(0, -difference) + "px";
    };
    // The dates change the height of the boxes, so they are placed again.
    htEnableFamilyTreeOption(dialog, { id: "htTreeShowDates", pref: htPrefsKeys.treeDates, viewer: "tree_dates", value: "no", onChange: function() {
        alignCouple();
        htCentralizeFamilyTree(center);
    } });
    alignCouple();

    var chartStyle = getComputedStyle(chart);
    var gap = parseFloat(chartStyle.columnGap);
    var sideWidth = (scroll.clientWidth - center.offsetWidth) / 2 - parseFloat(chartStyle.paddingLeft) - parseFloat(chartStyle.getPropertyValue("--ht-tree-arrow"));
    var maxDepth = Math.max(1, Math.floor(sideWidth / (center.offsetWidth + gap)));
    var maxRows = Math.max(6, Math.floor(scroll.clientHeight / 60));
    ["children", "parents"].forEach(function(direction) {
        var branches = htFamilyTreeBranch(htFamilyTreeData, personID, direction);
        var side = htFamilyTreeGroup(branches, direction, htFamilyTreeDepth(branches, maxDepth, maxRows), couple);
        side.classList.add((direction === "children") ? "htTreeDescendants" : "htTreeAscendants");
        chart.insertBefore(side, (direction === "children") ? column : null);
        if (direction === "children") {
            htAddFamilyTreeCoupleArrows(couple, side);
        }
    });
    // The tree opens with the descendants of the center.
    htSelectFamilyTreeArrow(chart, center.querySelector(".htTreeArrowLeft"));

    chart.dataset.center = personID;
    htPaintFamilyTree(chart, personID);

    var lastHeight = scroll.clientHeight;
    var centralize = function() {
        htCentralizeFamilyTree(center);
        lastHeight = scroll.clientHeight;
    };
    centralize();
    // The explanation takes space from the tree: keep the same people in the
    // middle of the screen when the reader opens or closes it.
    dialog.querySelector(".htTreeExplanation").addEventListener("toggle", function() {
        htDrawFamilyTreeLines();
        scroll.scrollTop += (lastHeight - scroll.clientHeight) / 2;
        lastHeight = scroll.clientHeight;
    });
    var keepVisible = htKeepFamilyTreeVisible(scroll);
    scroll.addEventListener("scroll", keepVisible);
    // Opening a branch changes the size of the tree.
    scroll.addEventListener("click", keepVisible);
    htEnableFamilyTreeDrag(scroll);
    // The size changes when the window is resized or the phone is rotated.
    var observer = new ResizeObserver(centralize);
    observer.observe(dialog);
    dialog.addEventListener("close", function() {
        observer.disconnect();
        dialog.remove();
    });
    return false;
}

function htMountPersonEvent(name, data, localLang, localCalendar) {
    var ret = "<b>"+name+"</b> ";
    var counter = 0;
    for (const i in data) {
        var ptr = data[i];
        if (!ptr.date_time && !ptr.date) {
            continue;
        }

        if (counter) {
            ret += " "+keywords[91]+" ";
        }
        const selDate = (ptr.date != undefined) ? ptr.date : ptr.date_time;
        ret += htMountSpecificDate(selDate[0], localLang, localCalendar)+" (";
        var sources = ptr.sources;
        for (const i in sources) { 
            let source = sources[i];
            if (i != 0) {
                ret += " ; ";
            }
            const fcnt = htFillHistorySourcesSelectFunction(source.type);
            const selLocalDate = source.date_time;
            let dateText = (source.date != undefined) ? ", "+htMountSpecificDate(selLocalDate, localLang, localCalendar) : "";
            ret += "<a href=\"#\" onclick=\"htCleanSources(); "+fcnt+"('"+source.uuid+"'); return false;\"><i>"+source.text+" "+dateText+"</i></a>";
        }

        ret += ")";
        counter++;
    }
    return ret;
}

function htMountPersonEvents(table) {
    var ret = "";
    if (!table.is_real) {
        return "<div class=\"no_personal_events_class\">"+keywords[95]+keywords[96]+keywords[97]+"</div>";
    }

    var localLang = $("#site_language").val();
    var localCalendar = $("#site_calendar").val();

    ret = "<div class=\"personal_events_class\">"+keywords[95];
    var begin = ret;

    var sex_gender = "";

    if (table.haplogroup != undefined && table.haplogroup.length > 0) {
        ret += "<b>"+keywords[103]+"</b>: ";
        for (const i in table.haplogroup) {
            var haplogroup = table.haplogroup[i]
            if (i != 0) {
                ret += "<br /> ";
            }

            var sources = haplogroup.sources;
            var lnk = haplogroup.deducedFrom ? keywords[168]+" "+haplogroup.deducedFrom : "";
            for (const i in sources) { 
                let source = sources[i];
                var fcnt = htFillHistorySourcesSelectFunction(source.type);
                var dateText = "";
                if  (source.date_time) {
                    dateText =  ", "+htMountSpecificDate(source.date_time, localLang, localCalendar);
                }

                lnk += "<a href=\"#\" onclick=\"htCleanSources(); "+fcnt+"('"+source.uuid+"'); return false;\"><i>"+source.text+" "+dateText+"</i></a>";
            }
            ret += haplogroup.haplogroup+" ("+haplogroup.type+") ("+lnk+")" ;
        }
        ret += "<br />" ;
    }

    if (table.sex && table.sex.length > 0) {
        sex_gender = table.sex;
    }

    if (table.gender && table.gender.length > 0) {
        sex_gender += " / "+table.gender;
    }

    if (sex_gender.length > 0) {
        ret += "<b>"+keywords[100]+"/"+keywords[101]+"</b>: "+sex_gender+"<br />";
    }

    if (table.birth) {
        ret += htMountPersonEvent(keywords[92], table.birth, localLang, localCalendar)+"<br />";
    }

    if (table.baptism) {
        ret += htMountPersonEvent(keywords[93], table.baptism, localLang, localCalendar)+"<br />";
    }

    if (table.surname) {
        ret += "<b>"+keywords[104]+"</b>: "+table.surname+"<br />";
    }

    if (table.patronymic) {
        ret += "<b>"+keywords[105]+"</b>: "+table.patronymic+"<br />";
    }

    if (table.death) {
        ret += htMountPersonEvent(keywords[94], table.death, localLang, localCalendar)+"<br />";
    }

    if (begin.length == ret.length) {
        ret += keywords[99];
    }
    ret += "</div>";

    return ret;
}

// Count the people and the relationships shown in one family block (book
// page). A relationship is counted once even when both sides list it (e.g.
// a child entry in the parent and a parents entry in the child); type
// "theory" is real, any other type is hypothetical. A relationship with an
// unknown person (placeholder named "Unknown", "Desconocido", ...) is not a
// known relationship, so it is not counted at all, unless that person had a
// child with a known spouse: the child proves the relationship, so the
// person is identified as that spouse's partner and is counted.
function htIsUnknownPersonName(name) {
    if (typeof name != "string") {
        return false;
    }
    return /^(unknown|not known|desconocid[oa]s?|desconhecid[oa]s?)(\s*\(.*\))?\.?$/i.test(name.trim());
}

function htFamilyPageStats(family) {
    var stats = { realPeople: 0, hypPeople: 0, realRel: 0, hypRel: 0 };
    var relations = new Map();
    var seenPeople = new Set();
    var people = family.people || [];
    // Names of the people listed on this page: their own entry decides
    // whether they are unknown, the name used in the reference is the
    // fallback for people listed elsewhere.
    var peopleNames = new Map();
    for (const i in people) {
        if (people[i] != undefined && people[i].id != undefined) {
            peopleNames.set(people[i].id, people[i].name);
        }
    }
    // Unknown people identified by a child they had with a known spouse.
    var identified = new Set();
    for (const i in people) {
        var owner = people[i];
        if (owner == undefined || owner.id == undefined) {
            continue;
        }
        var spouseNames = new Map();
        var ownerMarriages = owner.marriages || [];
        for (const j in ownerMarriages) {
            if (ownerMarriages[j].id != undefined) {
                spouseNames.set(ownerMarriages[j].id, ownerMarriages[j].name);
            }
        }
        var ownerChildren = owner.children || [];
        for (const j in ownerChildren) {
            var spouse = ownerChildren[j].marriage_id;
            if (ownerChildren[j].id == undefined || !spouse) {
                continue;
            }
            var spouseName = peopleNames.has(spouse) ? peopleNames.get(spouse) : spouseNames.get(spouse);
            var ownerUnknown = htIsUnknownPersonName(owner.name);
            var spouseUnknown = htIsUnknownPersonName(spouseName);
            if (ownerUnknown && !spouseUnknown) {
                identified.add(owner.id);
            } else if (!ownerUnknown && spouseUnknown) {
                identified.add(spouse);
            }
        }
    }
    var isUnknown = function(id, refName) {
        if (identified.has(id)) {
            return false;
        }
        var name = peopleNames.has(id) ? peopleNames.get(id) : refName;
        return htIsUnknownPersonName(name);
    };
    // When both sides list the same relationship with different types, the
    // hypothetical type wins, so the result does not depend on the order of
    // the people in the family.
    var addRelation = function(key, type) {
        var isReal = (type == "theory");
        if (!relations.has(key)) {
            relations.set(key, isReal);
        } else if (!isReal) {
            relations.set(key, false);
        }
    };

    for (const i in people) {
        var person = people[i];
        if (person == undefined || person.id == undefined || person.name == undefined || seenPeople.has(person.id)) {
            continue;
        }
        seenPeople.add(person.id);

        if (person.is_real) {
            stats.realPeople++;
        } else {
            stats.hypPeople++;
        }

        if (isUnknown(person.id, person.name)) {
            continue;
        }

        var parents = person.parents || [];
        for (const j in parents) {
            var couple = parents[j];
            if (couple.father_id && !isUnknown(couple.father_id, couple.father_name)) {
                addRelation("c:"+couple.father_id+":"+person.id, couple.type);
            }
            if (couple.mother_id && !isUnknown(couple.mother_id, couple.mother_name)) {
                addRelation("c:"+couple.mother_id+":"+person.id, couple.type);
            }
        }

        var marriages = person.marriages || [];
        for (const j in marriages) {
            var marriage = marriages[j];
            if (marriage.id == undefined || isUnknown(marriage.id, marriage.name)) {
                continue;
            }
            var pair = [person.id, marriage.id].sort();
            addRelation("m:"+pair[0]+":"+pair[1], marriage.type);
        }

        var spouseRefNames = new Map();
        for (const j in marriages) {
            if (marriages[j].id != undefined) {
                spouseRefNames.set(marriages[j].id, marriages[j].name);
            }
        }
        var children = person.children || [];
        for (const j in children) {
            var child = children[j];
            if (child.id == undefined || isUnknown(child.id, child.name)) {
                continue;
            }
            addRelation("c:"+person.id+":"+child.id, child.type);
            // The child's other parent, who may not list the child.
            var otherParent = child.marriage_id;
            if (otherParent && otherParent != person.id && !isUnknown(otherParent, spouseRefNames.get(otherParent))) {
                addRelation("c:"+otherParent+":"+child.id, child.type);
            }
        }
    }

    relations.forEach(function(isReal) {
        if (isReal) {
            stats.realRel++;
        } else {
            stats.hypRel++;
        }
    });

    return stats;
}

function htFamilyPageStatsHtml(family) {
    var stats = htFamilyPageStats(family);
    var rows = [
        [keywords[151], stats.realPeople],
        [keywords[152], stats.hypPeople],
        [keywords[153], stats.realRel],
        [keywords[154], stats.hypRel]
    ];
    var html = "<div class=\"tree-text family-page-stats\"><h4>"+keywords[150]+"</h4><table class=\"indigenous_period\"><tr><th>"+keywords[63]+"</th><th>"+keywords[64]+"</th></tr>";
    for (const i in rows) {
        html += "<tr><td>"+rows[i][0]+"</td><td>"+rows[i][1]+"</td></tr>";
    }
    return html + "</table></div>";
}

function htFillFamilies(page, table) {
    if (table.title) {
        $(document).prop('title', table.title);
    }

    const localLang = $("#site_language").val();
    const localCalendar = $("#site_calendar").val();
    if (table.documentsInfo && $("#overallInfo").length > 0) {
        var dIText = "<p><h3>"+keywords[53]+"</h3>"+keywords[59]+"</p>";
        if (table.documentsInfo.length == 4) {
            dIText += table.documentsInfo[3];
        }

        $("#overallInfo").html(dIText);

        if ($("#documentsInfoLang").length > 0) { $("#documentsInfoLang").html(table.documentsInfo[0]); }
        if ($("#documentsInfoCalendarName").length > 0) { $("#documentsInfoCalendarName").html(table.documentsInfo[1]); }
        if ($("#documentsInfoCalendarVisibleOption").length > 0) { $("#documentsInfoCalendarVisibleOption").html(table.documentsInfo[2]); }
    }

    if (table.periodOfTime && $("#periodOfTime").length > 0) {
        if (table.periodOfTime.length == 2) {
            var pOTText = "<p><h3>"+keywords[76]+"</h3>"+keywords[77]+"</p>";

            $("#periodOfTime").html(pOTText);

            if ($("#documentsPeriodOrigin").length > 0) { $("#documentsPeriodOrigin").html(table.periodOfTime[0]); }
            if ($("#documentsPeriodTime").length > 0) { $("#documentsPeriodTime").html(table.periodOfTime[1]); }
        }
    }

    if ($("#files").length > 0) {
        var csvgedtxt = keywords[108]+"<p><ul>";
        const csvgedLength = csvgedtxt.length;
        if (table.csv) {
            csvgedtxt += "<li><a href=\""+table.csv+"\" target=\"_blank\">CSV</a>: "+keywords[109]+"</li>";
        }

        if (table.gedcom) {
            csvgedtxt += "<li><a href=\""+table.gedcom+"\" target=\"_blank\">GEDCOM</a>: "+keywords[110]+"</li>";
        }
        if (csvgedLength != csvgedtxt.length) {
            csvgedtxt += "</ul></p>"+keywords[111];
            $("#files").html(csvgedtxt);
        }
    }

    var hasGeography = table.maps && Array.isArray(table.maps) && table.maps.length > 0;
    var geographyHtml = "";
    if (hasGeography) {
        var textMap = "<p><h3>"+keywords[79]+"</h3>"+keywords[80]+"</p>";

        for (const i in table.maps) {
            var currMap = table.maps[i];
            if (currMap.text == undefined || currMap.img == undefined) {
                continue;
            }

            var map_desc = htOverwriteHTDateWithText(currMap.text, currMap.date_time, localLang, localCalendar);
            var htImgSrcPrefix = htGetImgSrcPrefix();
            textMap += "<p class=\"desc\"><img src=\""+htImgSrcPrefix+currMap.img+"\" id=\"imgFamilyMap"+currMap.order+"\" onclick=\"htImageZoom('imgFamilyMap"+currMap.order+"', '0%')\" class=\"imgcenter\"/><b>"+keywords[81]+"</b> "+currMap.order+": "+map_desc+" "+keywords[82]+" "+keywords[83]+"</p>";
        }

        geographyHtml = textMap;
        // Clear outside container - will be inside book
        $("#maps").empty();
        if ($("#maps").length) $("#maps").hide();
    } else {
        $("#maps").empty();
        if ($("#maps").length) $("#maps").hide();
    }

    // prerequisites will be rendered inside book before introduction (see below)
    if (table.prerequisites && $("#pre_requisites").length > 0) {
        $("#pre_requisites").empty();
        $("#pre_requisites").hide();
    }

    if ($("#contribution").length > 0) {
        $("#contribution").html(keywords[54]);
    }

    $("#sources-lbl").html(keywords[5]);
    $("#tree-sources-lbl").html(keywords[5]);
    $("#tree-references-lbl").html(keywords[6]);
    $("#references-lbl").html(keywords[6]);
    $("#tree-holy_references-lbl").html(keywords[7]);
    $("#holy_references-lbl").html(keywords[7]);
    $("#tree-sm-references-lbl").html(keywords[75]);
    $("#tree-sm-lbl").html(keywords[75]);

    $("#index-identifier").html(keywords[135]);

    // --- Book per family: clear previous containers and create paginated book ---
    $("#trees").empty();
    $("#paper").empty();
    $("#index_list").empty();
    // Family Name Book title (translated via common_keywords.json:145) will be added inside first page (like Page Statistics)
    var _bookTitleIdx = 145;
    var _bookTitle = (typeof keywords !== 'undefined' && keywords.length > _bookTitleIdx && keywords[_bookTitleIdx]) ? keywords[_bookTitleIdx] : "Family Name Book";

    var families = table.families || [];
    var validFamilies = [];
    for (const i in families) {
        var f = families[i];
        if (f && f.id != undefined && f.name != undefined) validFamilies.push(f);
    }
    genealogicalStats.families = validFamilies.length;
    var totalPeople = 0;

    var introLabel = (function(){ var lang=$("#site_language").val()||"en-US"; if(lang.startsWith("pt")) return "Introdu\u00e7\u00e3o"; if(lang.startsWith("es")) return "Introducci\u00f3n"; return "Introduction";})();
    var introPages = htIntroductionPages(table.common, introLabel);
    var hasIntroSections = introPages.length > 0 && introPages[0].id !== "introduction";
    var bookPageLink = function(id, name) {
        return "<a href=\"javascript:void(0);\" onclick=\"htShowFamily('"+id+"');\">"+name+"</a>";
    };

    // Clear previous family data to avoid cross-file contamination when
    // navigating from one tree (e.g. bef0d876...) to another (376a5f3c...).
    // Without this, personNameMap/htFamilyTreeData retain entries from the previous
    // file and internal links can be rendered with stale ids.
    personNameMap.clear();
    htFamilyTreeData = htBuildFamilyTree(validFamilies);
    htFamilyTreeSource = { page: page, families: validFamilies, complete: htFamilyTreeLinkedFiles(validFamilies, [page]).length === 0 };

    // helper to show one family page at a time (book) - also handles index page
    // Always (re)define so the closure captures the current `page` (file id,
    // e.g. 376a5f3c...) instead of the first loaded file (bef0d876...).
    window.htShowFamily = function(familyId) {
        $("[id^='paper-family-']").not("#paper-familyNavBottom").hide();
        var sel = $("#paper-family-"+familyId);
        if (sel.length) sel.show();
        // Use the current file id from #loading (most reliable) with fallback
        // to the `page` captured for this htFillFamilies invocation.
        var curFileId = (function(){
            try {
                var v = $("#loading").val();
                if (v && v.length >= 36) return v.split('&')[0];
            } catch(e) {}
            return page;
        })();
        try { if (familyId !== 'index' && familyId.indexOf('introduction') !== 0 && familyId !== 'geography') htSetCurrentLinkBasis(curFileId, familyId); } catch(e) {}
        // scroll to selected page
        try { htScrollToID("#paper-family-"+familyId); } catch(e) {}
    };
    // also allow returning to patriarchs index via htShowFamily('index')
    window.htShowFamilyIndex = function(){ window.htShowFamily('index'); };

    // book pages start at 0 - top navigation is the existing #dnavigationup outside #paper
    var paperIdx = 0;

    // --- First page of book: Patriarch/Matriarch index ---
    if ($("#paper-family-index").length === 0) {
        htAddPaperDivs("#paper", "family-index", "", "", "", paperIdx++);
    } else {
        paperIdx++;
    }
    var $idxBlock = $("#index");
    if ($idxBlock.length) {
        // Use .html instead of .append(detach) - append was not rendering
        if ($idxBlock.closest("#paper-family-index").length === 0) {
            var idxHtml = $idxBlock.prop('outerHTML');
            $idxBlock.remove();
            $("#paper-family-index").html($("#paper-family-index").html() + idxHtml);
        }
        $("#index").show();
        $("#index_list").show();
    } else {
        // fallback if #index not present in tree.html
        $("#paper-family-index").html($("#paper-family-index").html() + "<div id=\"index\"><h4 id=\"index-identifier\"></h4><ol id=\"index_list\"></ol></div>");
        $("#index-identifier").html(keywords[135]);
    }
    // Add Family Name Book title before book, like Page Statistics (H3) - use .html as requested (append was not working)
    var $bt = $("#family-book-title");
    if ($bt.length) {
        $bt.html(_bookTitle);
        $bt.css("display", "block");
        $bt.show();
        $bt.html(_bookTitle);
    } else {
        $("#paper").before("<h3 id=\"family-book-title\" style=\"text-align:center; margin:20px 0 15px 0; display:block;\">"+_bookTitle+"</h3>");
        $("#family-book-title").html(_bookTitle);
        $("#family-book-title").css("display", "block");
        $("#family-book-title").show();
    }
    // ensure list is empty before filling (it was cleared above, but after detach keep empty)
    // $("#index_list") already empty

    // --- Prerequisites page: before Introduction in the book ---
    var hasPrerequisites = table.prerequisites && Array.isArray(table.prerequisites) && table.prerequisites.length > 0;
    var hasIntroductionForPrereq = table.common && Array.isArray(table.common) && table.common.length > 0;
    if (hasPrerequisites) {
        htAddPaperDivs("#paper", "family-prerequisites", "", "", "", paperIdx++);
        var prHtml = "";
        var localLangPrereq = $("#site_language").val();
        var localCalPrereq = $("#site_calendar").val();
        for (const i in table.prerequisites) {
            let pr = table.prerequisites[i];
            prHtml += (typeof pr === "string") ? "<p>"+ pr + "</p>" : htParagraphFromObject(pr, localLangPrereq, localCalPrereq);
        }
        $("#paper-family-prerequisites").html("<div id=\"pre_requisites_inside\">"+prHtml+"</div>");
        var prereqLabel = (function(){
            var lang = $("#site_language").val() || "en-US";
            if (lang.startsWith("pt")) return "Pr\u00e9-requisitos";
            if (lang.startsWith("es")) return "Prerrequisitos";
            return "Prerequisites";
        })();
        $("#index_list").prepend("<li id=\"lnk-prerequisites\"><a href=\"javascript:void(0);\" onclick=\"htShowFamily('prerequisites');\">"+prereqLabel+"</a></li>");
        var prereqPrev = "<a href=\"javascript:void(0);\" onclick=\"htShowFamily('index');\">"+keywords[135]+"</a>";
        var prereqNext = hasGeography ? "<a href=\"javascript:void(0);\" onclick=\"htShowFamily('geography');\">"+(keywords[79]||"Geography")+"</a>" : (hasIntroductionForPrereq ? bookPageLink(introPages[0].id, introPages[0].name) : (validFamilies.length>0 ? "<a href=\"javascript:void(0);\" onclick=\"htShowFamily('"+validFamilies[0].id+"');\">"+validFamilies[0].name+"</a>" : "&nbsp;"));
        var prereqMiddle = "<a href=\"javascript:void(0);\" onclick=\"htShowFamily('index');\">"+keywords[135]+"</a>";
        var prereqNav = "<p><table class=\"book_navigation\" style=\"width:100%;margin-top:20px;\"><tr><td style=\"width:33%;text-align:left;\">"+keywords[56]+"</td><td style=\"width:34%;text-align:center;\">"+keywords[57]+"</td><td style=\"width:33%;text-align:right;\">"+keywords[58]+"</td></tr><tr><td style=\"width:33%;text-align:left;\">"+prereqPrev+"</td><td style=\"width:34%;text-align:center;\">"+prereqMiddle+"</td><td style=\"width:33%;text-align:right;\">"+prereqNext+"</td></tr></table></p>";
        $("#paper-family-prerequisites").prepend(prereqNav);
        $("#paper-family-prerequisites").append(prereqNav);
    }

    // --- Geography page: maps vector before Introduction ---
    var hasIntroduction = table.common && Array.isArray(table.common) && table.common.length > 0;
    if (hasGeography) {
        htAddPaperDivs("#paper", "family-geography", "", "", "", paperIdx++);
        $("#paper-family-geography").html(geographyHtml);
        var geoLabel = keywords[79] || "Geography";
        // Add to index after Prerequisites (or first if none), before Introduction
        var $prereqLnk = $("#lnk-prerequisites");
        if ($prereqLnk.length) {
            $prereqLnk.after("<li id=\"lnk-geography\"><a href=\"javascript:void(0);\" onclick=\"htShowFamily('geography');\">"+geoLabel+"</a></li>");
        } else {
            $("#index_list").prepend("<li id=\"lnk-geography\"><a href=\"javascript:void(0);\" onclick=\"htShowFamily('geography');\">"+geoLabel+"</a></li>");
        }
        // navigation for geography page
        var prereqLabelForGeo = (function(){ var lang=$("#site_language").val()||"en-US"; if(lang.startsWith("pt")) return "Pr\u00e9-requisitos"; if(lang.startsWith("es")) return "Prerrequisitos"; return "Prerequisites";})();
        var geoPrev = hasPrerequisites ? "<a href=\"javascript:void(0);\" onclick=\"htShowFamily('prerequisites');\">"+prereqLabelForGeo+"</a>" : "<a href=\"javascript:void(0);\" onclick=\"htShowFamily('index');\">"+keywords[135]+"</a>";
        var geoNext = hasIntroduction ? bookPageLink(introPages[0].id, introPages[0].name) : (validFamilies.length>0 ? "<a href=\"javascript:void(0);\" onclick=\"htShowFamily('"+validFamilies[0].id+"');\">"+validFamilies[0].name+"</a>" : "&nbsp;");
        var geoMiddle = "<a href=\"javascript:void(0);\" onclick=\"htShowFamily('index');\">"+keywords[135]+"</a>";
        var geoNav = "<p><table class=\"book_navigation\" style=\"width:100%;margin-top:20px;\"><tr><td style=\"width:33%;text-align:left;\">"+keywords[56]+"</td><td style=\"width:34%;text-align:center;\">"+keywords[57]+"</td><td style=\"width:33%;text-align:right;\">"+keywords[58]+"</td></tr><tr><td style=\"width:33%;text-align:left;\">"+geoPrev+"</td><td style=\"width:34%;text-align:center;\">"+geoMiddle+"</td><td style=\"width:33%;text-align:right;\">"+geoNext+"</td></tr></table></p>";
        $("#paper-family-geography").prepend(geoNav);
        $("#paper-family-geography").append(geoNav);
    }

    // --- Introduction page: common vector on top of families ---
    if (hasIntroduction) {
        var $commonBlock = $("#common");
        if (hasIntroSections) {
            // each section is rendered in its own page of the book
            $commonBlock.empty();
        }
        var localLangIntro = $("#site_language").val();
        var localCalIntro = $("#site_calendar").val();
        for (var ip = 0; ip < introPages.length; ip++) {
            htAddPaperDivs("#paper", "family-"+introPages[ip].id, "", "", "", paperIdx++);
            var $introPage = $("#paper-family-"+introPages[ip].id);
            if (!hasIntroSections && $commonBlock.length && $commonBlock.children().length > 0) {
                $introPage.append($commonBlock.detach());
                $commonBlock.show();
            } else {
                // sections, or #common was empty due to earlier detach or not yet filled
                var introHtml = "";
                for (var ci = 0; ci < introPages[ip].entries.length; ci++) {
                    introHtml += htCommonEntryHtml(introPages[ip].entries[ci], localLangIntro, localCalIntro);
                }
                $introPage.html(hasIntroSections ? introHtml : "<div id=\"common\">"+introHtml+"</div>");
            }
        }

        var introItem = "<li id=\"lnk-introduction\">";
        if (hasIntroSections) {
            introItem += introLabel+"<ol>";
            introPages.forEach(function(introPage) {
                introItem += "<li id=\"lnk-"+introPage.id+"\">"+bookPageLink(introPage.id, introPage.name)+"</li>";
            });
            introItem += "</ol>";
        } else {
            introItem += bookPageLink("introduction", introLabel);
        }
        introItem += "</li>";
        var prereqLabelForIntro = (function(){ var lang=$("#site_language").val()||"en-US"; if(lang.startsWith("pt")) return "Pr\u00e9-requisitos"; if(lang.startsWith("es")) return "Prerrequisitos"; return "Prerequisites";})();
        if ($("#lnk-geography").length) {
            $("#lnk-geography").after(introItem);
        } else if (hasPrerequisites) {
            $("#lnk-prerequisites").after(introItem);
        } else {
            $("#index_list").prepend(introItem);
        }
        // navigation for introduction pages (the first one goes back to Geography if exists, the last one goes to the first family)
        var beforeIntro = hasGeography ? bookPageLink("geography", keywords[79]||"Geography") : (hasPrerequisites ? bookPageLink("prerequisites", prereqLabelForIntro) : bookPageLink("index", keywords[135]));
        var afterIntro = validFamilies.length>0 ? bookPageLink(validFamilies[0].id, validFamilies[0].name) : "&nbsp;";
        var introMiddle = bookPageLink("index", keywords[135]);
        introPages.forEach(function(introPage, pos) {
            var introPrev = (pos > 0) ? bookPageLink(introPages[pos-1].id, introPages[pos-1].name) : beforeIntro;
            var introNext = (pos < introPages.length-1) ? bookPageLink(introPages[pos+1].id, introPages[pos+1].name) : afterIntro;
            var introNav = "<p><table class=\"book_navigation\" style=\"width:100%;margin-top:20px;\"><tr><td style=\"width:33%;text-align:left;\">"+keywords[56]+"</td><td style=\"width:34%;text-align:center;\">"+keywords[57]+"</td><td style=\"width:33%;text-align:right;\">"+keywords[58]+"</td></tr><tr><td style=\"width:33%;text-align:left;\">"+introPrev+"</td><td style=\"width:34%;text-align:center;\">"+introMiddle+"</td><td style=\"width:33%;text-align:right;\">"+introNext+"</td></tr></table></p>";
            $("#paper-family-"+introPage.id).prepend(introNav);
            $("#paper-family-"+introPage.id).append(introNav);
        });
    }


    // --- Patriarch/Matriarch list as an index with surrounding navigation ---
    (function(){
        var idxNext = "";
        var idxPrev = "&nbsp;";
        var idxMiddle = "<a href=\"javascript:void(0);\" onclick=\"htShowFamily('index');\">"+keywords[135]+"</a>";
        if (hasPrerequisites) {
            var prereqLabelIdx = (function(){ var lang=$("#site_language").val()||"en-US"; if(lang.startsWith("pt")) return "Pr\u00e9-requisitos"; if(lang.startsWith("es")) return "Prerrequisitos"; return "Prerequisites";})();
            idxNext = "<a href=\"javascript:void(0);\" onclick=\"htShowFamily('prerequisites');\">"+prereqLabelIdx+"</a>";
        } else if (hasGeography) {
            idxNext = "<a href=\"javascript:void(0);\" onclick=\"htShowFamily('geography');\">"+(keywords[79]||"Geography")+"</a>";
        } else if (hasIntroduction) {
            idxNext = bookPageLink(introPages[0].id, introPages[0].name);
        } else if (validFamilies.length>0) {
            idxNext = "<a href=\"javascript:void(0);\" onclick=\"htShowFamily('"+validFamilies[0].id+"');\">"+validFamilies[0].name+"</a>";
        } else {
            idxNext = "&nbsp;";
        }
        var idxNav = "<p><table class=\"book_navigation\" style=\"width:100%;margin-top:20px;\"><tr><td style=\"width:33%;text-align:left;\">"+keywords[56]+"</td><td style=\"width:34%;text-align:center;\">"+keywords[57]+"</td><td style=\"width:33%;text-align:right;\">"+keywords[58]+"</td></tr><tr><td style=\"width:33%;text-align:left;\">"+idxPrev+"</td><td style=\"width:34%;text-align:center;\">"+idxMiddle+"</td><td style=\"width:33%;text-align:right;\">"+idxNext+"</td></tr></table></p>";
        $("#paper-family-index").prepend(idxNav);
        $("#paper-family-index").append(idxNav);
    })();

    for (var fi = 0; fi < validFamilies.length; fi++) {
        var family = validFamilies[fi];
        var family_id = family.id;
        // index linking to book page - direct jump to book page
        $("#index_list").append("<li id=\"lnk-"+family_id+"\"><a href=\"javascript:void(0);\" onclick=\"htShowFamily('"+family_id+"');\">"+keywords[8] + " : " +family.name+"</a></li>");

        // create book page for this family
        htAddPaperDivs("#paper", "family-"+family_id, "", "", "", paperIdx++);

        // statistics of the people and relationships shown on this page
        $("#paper-family-"+family_id).append(htFamilyPageStatsHtml(family));

        // family header/history container inside book page
        $("#paper-family-"+family_id).append("<div id=\"hist-"+family_id+"\"></div>");

        htAppendFamilyData("hist",
                   family_id,
                   undefined,
                   family.name,
                   family,
                   page);

        if (family.people != undefined) {
            var people = family.people;
            totalPeople += people.length;
            for (const j in people) {
                if (people[j].id == undefined ||
                    people[j].name == undefined) {
                    continue;
                }
                var person_id = people[j].id;
                $("#hist-"+family_id).append("<div id=\"tree-"+person_id+"\" class=\"tree-person-text\"></div>");
                personNameMap.set(people[j].id, people[j].fullname);
                htAppendFamilyData("tree",
                           person_id,
                           family_id,
                           people[j].fullname,
                           people[j],
                           page);
            }
        }

        // per-family prev/next navigation (book) with middle link to patriarchs index – first row plain Previous/Route/Next, second row destination only (no Prev/Route/Next prefix)
        var prevLink = "", nextLink = "";
        if (fi > 0) {
            var prevF = validFamilies[fi-1];
            prevLink = "<a href=\"javascript:void(0);\" onclick=\"htShowFamily('"+prevF.id+"');\">"+prevF.name+"</a>";
        } else if (hasIntroduction) {
            prevLink = bookPageLink(introPages[introPages.length-1].id, introPages[introPages.length-1].name);
        } else if (hasGeography) {
            var geoLabelPrev = keywords[79] || "Geography";
            prevLink = "<a href=\"javascript:void(0);\" onclick=\"htShowFamily('geography');\">"+geoLabelPrev+"</a>";
        } else if (hasPrerequisites) {
            var prereqLabelPrev = (function(){ var lang=$("#site_language").val()||"en-US"; if(lang.startsWith("pt")) return "Pr\u00e9-requisitos"; if(lang.startsWith("es")) return "Prerrequisitos"; return "Prerequisites";})();
            prevLink = "<a href=\"javascript:void(0);\" onclick=\"htShowFamily('prerequisites');\">"+prereqLabelPrev+"</a>";
        } else {
            prevLink = "&nbsp;";
        }
        if (fi < validFamilies.length -1) {
            var nextF = validFamilies[fi+1];
            nextLink = "<a href=\"javascript:void(0);\" onclick=\"htShowFamily('"+nextF.id+"');\">"+nextF.name+"</a>";
        } else {
            nextLink = "&nbsp;";
        }
        var middleLink = "<a href=\"javascript:void(0);\" onclick=\"htShowFamily('index');\">"+keywords[135]+"</a>";
        var bookNav = "<p><table class=\"book_navigation\" style=\"width:100%;margin-top:20px;\"><tr><td style=\"width:33%;text-align:left;\">"+keywords[56]+"</td><td style=\"width:34%;text-align:center;\">"+keywords[57]+"</td><td style=\"width:33%;text-align:right;\">"+keywords[58]+"</td></tr><tr><td style=\"width:33%;text-align:left;\">"+prevLink+"</td><td style=\"width:34%;text-align:center;\">"+middleLink+"</td><td style=\"width:33%;text-align:right;\">"+nextLink+"</td></tr></table></p>";
        $("#paper-family-"+family_id).prepend(bookNav);
        $("#paper-family-"+family_id).append(bookNav);
    }

    // show patriarchs index as first page by default, or family matching selector/person_id
    if (validFamilies.length > 0) {
        var initialFamily = 'index';
        var selDest = $("#selector").val();
        if (selDest && selDest.length > 1) {
            // find family matching selector directly, or family that contains this person
            for (var k=0;k<validFamilies.length;k++) {
                var fam = validFamilies[k];
                if (fam.id === selDest) { initialFamily = fam.id; break; }
                if (fam.people) {
                    for (var p=0;p<fam.people.length;p++) {
                        if (fam.people[p].id === selDest) { initialFamily = fam.id; break; }
                    }
                    if (initialFamily !== 'index') break;
                }
            }
        }
        $("[id^='paper-family-']").not("#paper-familyNavBottom").hide();
        $("#paper-family-"+initialFamily).show();
    }

    genealogicalStats.people = totalPeople;

    // totals of the family statistics for the whole file (Page Statistics)
    var allPeople = [];
    for (var ai = 0; ai < validFamilies.length; ai++) {
        allPeople = allPeople.concat(validFamilies[ai].people || []);
    }
    var fileStats = htFamilyPageStats({ people: allPeople });
    genealogicalStats.real_people = fileStats.realPeople;
    genealogicalStats.hypothetical_people = fileStats.hypPeople;
    genealogicalStats.real_relationships = fileStats.realRel;
    genealogicalStats.hypothetical_relationships = fileStats.hypRel;


    var destination = $("#selector").val();
    if (destination != undefined && destination != null && destination.length > 1) {
        var localObject = $("#name-"+destination).val();
        // #name-xxx is an h3 element, not an input, so .val() is undefined.
        // Fallback to checking existence via jQuery length.
        var hasTarget = (localObject != undefined) || $("#name-"+destination).length > 0;
        if (hasTarget) {
            htScrollToID("#name-"+destination);
        }
    }
    htLoadPage('tree','json', '', false);
 
    if (table.exercise_v2 != undefined && table.exercise_v2.constructor === vectorConstructor) {
        htWriteQuestions(table.exercise_v2, "", 0);
    }

    // Families with levels of the game Playing with Sources show it instead of
    // the questions. keywords[156] is the localized board of the game.
    if (table.game_v2 != undefined && table.game_v2.constructor === vectorConstructor) {
        htAddPaperDivs("#paper", "sourcesGame", keywords[156], "", "", 0);
        htWriteGame(table.game_v2, "", 0);
    }

    if (table.date_time != undefined && table.date_time.constructor === vectorConstructor) {
        htFillHTDate(table.date_time);
    } else if (table.fill_dates != undefined && table.fill_dates.constructor === vectorConstructor) {
        htFillHTDate(table.fill_dates);
    }

    // bottom navigation after questions (one on top via #dnavigationup, one after questions)
    if (validFamilies.length > 0) {
        htAddPaperDivs("#paper", "familyNavBottom", "<p class=\"dynamicNavigation\"></p>", "<hr class=\"limit\" />", "", paperIdx++);
    }

    $("#loading_msg").hide();
    if (typeof htWriteNavigation !== "undefined") htWriteNavigation();
}

//
//    Mount Overall Page Section
//

function htFillPrimarySource(id)
{
    htFillSource("#tree-source", primarySourceMap, id);
}

function htFillReferenceSource(id)
{
    htFillSource("#tree-ref", refSourceMap, id);
}

function htFillHolySource(id)
{
    htFillSource("#tree-holy-ref", holyRefSourceMap, id);
}

function htFillSMSource(id)
{
    htFillSource("#tree-sm-ref", smSourceMap, id);
}

function htFillClassContentV2(table, last_update, page_authors, page_reviewers, index) {
    const localLang = $("#site_language").val();
    const localCalendar = $("#site_calendar").val();

    if ($("#htaudio").length > 0 && table.audio) {
        htAddAudio(table.audio);
    }
    htFillDivAuthorsContent("#paper", last_update, page_authors, page_reviewers);

    // Clear slides from the previous content, but keep the ones rendered on
    // family book pages. htFillFamilies() loads tree.json through this
    // function after building the family pages, and removing those slides
    // would leave their carriers (e.g. Altar Q) empty.
    $(".htSlide, .htSlides").not("[id^='paper-family-'] .htSlide, [id^='paper-family-'] .htSlides").remove();

    var idx = 0;
    var navigationPage = "";
    if (index) {
        navigationPage = "<p class=\"dynamicNavigation\"></p>";
        htAddPaperDivs("#paper", "indexTop", navigationPage, "", "<hr class=\"limit\" />", idx);
        idx++;
    }

    for (const i in table.content) {
        let content = table.content[i];

        for (const j in content.text) {
            var localObj = content.text[j];
            var text = (localObj.text != undefined) ? htParagraphFromObject(localObj, localLang, localCalendar) : localObj;
            if ($("#"+content.id).length > 0) {
                $("#"+content.id).html(text);
            } else {
                htAddPaperDivs("#paper", content.id + "_"+j, text, "", "", idx);
            }
        }
        idx++;
    }

    if (table.exercise_v2) {
        htWriteQuestions(table.exercise_v2, "", idx);
    }

    if (table.game_v2) {
        htWriteGame(table.game_v2, "", 1);
    }

    if (table.date_time) {
        htFillHTDate(table.date_time);
    }

    htAddPaperDivs("#paper", "repeat-index", navigationPage, "<hr class=\"limit\" />", "", idx);
}

function htAddAudio(data) {
    var audioText = keywords[106];
    var counter = 0;
    for (const i in data) {
        var audio = data[i];
        if (audio.url == undefined || audio.url.length == 0) {
            continue;
        }

        if (i % 2 == 0) {
            counter++;
        }

        if (audio.spotify != undefined && audio.spotify == true) {
            audioText +=  ": <a href=\""+audio.url+"\" target=\"_blank\"> <i class=\"fa-brands fa-spotify\" target=\"_blank\" style=\"font-size: 1.0em;\"></i> "+keywords[107]+" "+counter+"</a>";
        } else {
            var audioURL = (audio.external != undefined && audio.external == false) ? "audio/"+audio.url : audio.url;
            audioText += " <audio controls preload=\"none\"><source src=\""+audioURL+"\" type=\"audio/ogg\"></audio>";
        }
    }
    $("#htaudio").html(audioText);
}

// Appends an index list item built through DOM APIs. Link names may contain
// <i>...</i> markup (date placeholders are already replaced by plain text), so
// that markup is recreated with elements rather than parsed from an HTML
// string. This keeps values read from the page (language/calendar selectors)
// out of the HTML parser.
function htAppendNameAsDom($parent, name) {
    const text = (name == undefined) ? "" : String(name);
    let italic = false;
    for (const part of text.split(/(<\/?i>)/i)) {
        if (/^<i>$/i.test(part)) {
            italic = true;
        } else if (/^<\/i>$/i.test(part)) {
            italic = false;
        } else if (part.length > 0) {
            $parent.append(italic ? $("<i>").text(part) : document.createTextNode(part));
        }
    }
}

// Encodes a single URL parameter and validates a local link before it is set as
// an href, so DOM-derived values cannot inject markup or a javascript: URL.
function htSafeParam(value) {
    return encodeURIComponent(String(value == undefined ? "" : value));
}

function htSafeHref(url) {
    const str = String(url == undefined ? "" : url).trim();
    if (/^(?:https?:|[/?#]|\.{1,2}\/)/i.test(str)) {
        return str;
    }
    return "#";
}

function htAppendLinkedListItem(target, id, href, linkName, suffix, page, arg, style) {
    const $link = $("<a>").attr("href", htSafeHref(href));
    htAppendNameAsDom($link, linkName);
    $link.on("click", function(event) {
        event.preventDefault();
        htLoadPage(page, "html", arg, false);
    });
    const $item = $("<li>").attr("id", id);
    if (style != undefined) {
        $item.attr("style", style);
    }
    $item.append($link);
    if (suffix != undefined) {
        $item.append(suffix);
    }
    $item.appendTo(target);
}

function htFillMixedMapList(table, target, time_vector) {
    const localLang = $("#site_language").val();
    const localCalendar = $("#site_calendar").val();
    for (const i in table) {
        let item = table[i];
        var text = (item.date_time != undefined) ? htOverwriteHTDateWithText(item.desc, item.date_time, localLang, localCalendar) : item.desc;
        if (item.family_id != undefined && item.family_id.length > 0) {
            var person =  (item.person_id != undefined && item.person_id.length > 0 )? item.family_id+"&person_id="+item.person_id : item.family_id ;
            var href = "?page=tree&arg="+htSafeParam(item.family_id);
            if (item.person_id != undefined && item.person_id.length > 0) {
                href += "&person_id="+htSafeParam(item.person_id);
            }
            href += "&lang="+htSafeParam(localLang)+"&cal="+htSafeParam(localCalendar);
            htAppendLinkedListItem("#"+target, i, href, item.name, ": "+text, "tree", person);
        } else if (item.id != undefined && item.name != undefined && item.desc != undefined) {
            htAppendLinkedListItem("#"+target, i, "?page=class_content&arg="+htSafeParam(item.id)+"&lang="+htSafeParam(localLang)+"&cal="+htSafeParam(localCalendar), item.name, ": "+text, "class_content", item.id);
        }
    }
}


function htFillGroupList(table, target, page, date_time) {
    const $target = $("#" + target);
    const localLang = $("#site_language").val();
    const localCalendar = $("#site_calendar").val();
    for (const i in table) {
        const item = table[i];
        var additional = "";
        if (item.id != "date_time") {
            const links = [];
            if (item.csv) {
                links.push(`<a href="${item.csv}" target="_blank">CSV</a>`);
            }
            if (item.gedcom) {
                links.push(`<a href="${item.gedcom}" target="_blank">GEDCOM</a>`);
            }
            const additional = links.length ? ` (${links.join(", ")})` : "";

            const modifiedText = (date_time == undefined) ? item.name : htOverwriteHTDateWithText(item.name, date_time, localLang, localCalendar);

            htAppendLinkedListItem($target, item.id, "?page="+htSafeParam(page)+"&arg="+htSafeParam(item.id)+"&lang="+htSafeParam(localLang)+"&cal="+htSafeParam(localCalendar), modifiedText, ": "+item.desc+" "+additional, page, item.id);
        } else {
            if (item.text.constructor === vectorConstructor) {
                htFillHTDate(item.text);
            }
        }
    }
}

function htFillSubMapList(table, target) {
    const localLang = $("#site_language").val();
    const localCalendar = $("#site_calendar").val();
    for (const i in table) {
        const item = table[i];
        switch(item.page) {
            case "class_content":
                if (item.id != undefined && item.name != undefined && item.desc != undefined) {
                    htAppendLinkedListItem("#"+target, i, "?page=class_content&arg="+htSafeParam(item.id)+"&lang="+htSafeParam(localLang)+"&cal="+htSafeParam(localCalendar), item.name, ": "+item.desc, "class_content", item.id);
                }
                break;
            case "tree":
            default:
                if (item.person_id != undefined && item.family_id != undefined && item.family_id.length > 0 && item.fullname != undefined && item.desc != undefined) {
                    htAppendLinkedListItem("#"+target, i, "?page=tree&arg="+htSafeParam(item.family_id)+"&person_id="+htSafeParam(item.person_id)+"&lang="+htSafeParam(localLang)+"&cal="+htSafeParam(localCalendar), item.fullname, ": "+item.desc, "tree", item.family_id+"&person_id="+item.person_id);
                }
        }
    }
}

function htUpdateIndexSelector(table, targetId) {
    if (!Array.isArray(table)) return;

    for (const i in table) {
        let item = table[i];
        if ($(targetId+' option[value="'+item.dir+'"]').length > 0) {
            $(targetId+' option[value="'+item.dir+'"]').text(item.text);
        }
    }

    const $target = $(targetId);
    const currentValue = $target.val();

    $(targetId).val(currentValue);
}

function htUpdateAvailableLanguages(table) {
    if (!Array.isArray(table)) return;

    for (const i in table) {
        let item = table[i];
        if ($('#site_language option[value="'+item.dir+'"]').length > 0 && !item.available) {
            $('#site_language option[value="'+item.dir+'"]').remove();
        }
    }
}

function htResetFirstLoad() {
    $("#ht_first_load").text(Math.floor(Date.now()/1000));
    $("#messages").html("&nbsp;").hide();
}

function htCheckBreakReminder() {
    var loadTime = parseInt($("#ht_first_load").text());
    if (isNaN(loadTime)) { return; }
    var minutes = parseInt($("#site_recreio").val()) || 30;
    if (Math.floor(Date.now()/1000) - loadTime >= minutes * 60) {
        $("#messages").html(keywords[140]).show();
    }
}

function htFillKeywords(table) {
    htResetFirstLoad();
    if (!Array.isArray(table)) { return; }

    const MIN_LENGTH = 75;
    if (table.length < MIN_LENGTH) {
        console.warn(`Insufficient keywords: need ${MIN_LENGTH}, got ${table.length}`);
        return;
    }

    keywords = [];
    for (const i in table) {
        keywords.push(table[i]);
    }

    $("#index_theme").html(keywords[74]);
    htRefreshTopButtonTooltips();
    htUpdateCurrentDateOnIndex();
    setInterval(htCheckBreakReminder, 60000);
    htCheckBreakReminder();
}

function htFillMathKeywords(table) {
    if (!Array.isArray(table)) { return; }

    mathKeywords = [];
    for (const i in table) {
        mathKeywords.push(table[i]);
    }
}

function htFillHistorySourcesSelectFunction(id)
{
    const map = {
        0: "htFillPrimarySource",
        1: "htFillReferenceSource",
        2: "htFillHolySource",
        3: "htFillSMSource"
    };

    return map[id] || map[3];
}

function htSelectIndexMap(index)
{
    const map = {
        history: htHistoryIdx,
        literature: htLiteratureIdx,
        words: htWordsIdx,
        first_steps: htFirstStepsIdx,
        first_steps_volume2: htFirstStepsVolume2Idx,
        sun_tzu_chess: htSunTzuChessIdx,
        shapes: htShapesIdx,
        math_games: htMathGamesIdx,
        text_game: htTextGameIdx,
        historical_game: htHistoricalGameIdx,
        board_game: htBoardGameIdx,
        families: htFamilyIdx,
        indigenous_who: htIndigenousWhoIdx,
        myths_believes: htMythsBelievesIdx,
        historical_events: htHistoricalEventsIdx,
        physics: htPhysicsIdx,
        philosophy: htPhilosophyIdx,
        chemistry: htChemicalIdx,
        biology: htBiologyIdx,
        atlas: htAtlasIdx,
        gallery: htGalleryIdx,
        documentation: htDocumentationIdx
    };

    return map[index];
}

function htSelectIndexName(index) {
    // The title of the index page (e.g. "Universe" for physics.json) is the
    // authoritative name: it keeps the navigation in sync with the page the
    // link points to and with the sidebar menu.
    if (typeof htIndexTitles[index] === "string" && htIndexTitles[index].length > 0) {
        return htIndexTitles[index];
    }

    const map = {
        families: keywords[8],
        first_steps: keywords[121],
        first_steps_volume2: keywords[136],
        sun_tzu_chess: "Sun Tzu, chess and math",
        shapes: keywords[142],
        atlas: "Atlas",
        literature: keywords[122],
        words: keywords[149],
        indigenous_who: keywords[123],
        myths_believes: keywords[124],
        history: keywords[125],
        math_games: keywords[126],
        text_game: keywords[148],
        historical_game: keywords[155],
        physics: keywords[127],
        chemistry: keywords[128],
        biology: keywords[129],
        historical_events: keywords[130],
        philosophy: keywords[138],
        gallery: keywords[143],
        documentation: keywords[147],
    };

    return map[index] || "Undefined";
}

function htUpdateNavigationTitle(currentIdx, title, indexName)
{
    var pageHeader = $("#header").html();

    if (currentIdx == 0) {
        $("#header").removeClass();
        $("#header").removeAttr("style");
        $("#header").addClass("top-bar-inside-left");
        pageHeader = title+" ("+indexName+")";
    } else {
        const ww = window.innerWidth;
        var fontSize = 0;
        if (ww < 992) {
            fontSize = 0.8;
        } else if (ww < 1200) {
            fontSize = 1.0;
        } else {
            fontSize = 1.2;
        }

        $("#header").css("font-size", fontSize+"em");
        $("#header").css("font-weight", "bold");
        pageHeader += "; "+title+" ("+indexName+")";
    }

    $("#header").html(pageHeader);
}

var htNavigationHoverBound = false;

function htBindNavigationHover()
{
    if (htNavigationHoverBound) {
        return;
    }
    htNavigationHoverBound = true;
    $(document).on('mouseenter', '.book_navigation tr.ht_nav_white', function() {
        $(this).css('background-color', '#e4e4e4');
    }).on('mouseleave', '.book_navigation tr.ht_nav_white', function() {
        $(this).css('background-color', '#FFFFFF');
    });
}

function htBuildNavigationSteps(ptr, idx, index, idxName, bgColor)
{
    var prev = "";
    var pageName = "";
    var selector = "";
    if (ptr.prev == index) {
        prev = "<a href=\"?page="+index+"\" onclick=\"htLoadPage('"+index+"','html', '', false); return false;\"><span>"+keywords[60]+" ("+idxName+")</span></a>";
    } else {
        var prevPtr = idx.get(ptr.prev);
        selector = ptr.prev.split(":");
        pageName = (index == "families" || prevPtr.additional != undefined) ? "tree" : "class_content";
        var lprev = "";
        if (prevPtr.additional != undefined) {
            lprev = (prevPtr.additional.length > 1) ? selector[0]+"&person_id="+prevPtr.additional: selector[0];
        } else {
            lprev = selector[0];
        }

        prev = "<a href=\"?page="+pageName+"&arg="+lprev+"\" onclick=\"htLoadPage('"+pageName+"', 'html', '"+lprev+"', false); return false;\">"+prevPtr.name+"</a>";
    }

    var next = "";
    if (ptr.next == undefined) {
        next = "&nbsp;";
    } else {
        var nextPtr = idx.get(ptr.next);
        selector = ptr.next.split(":");
        pageName = (index == "families" || nextPtr.additional != undefined) ? "tree" : "class_content";

        var lnext = "";
        if (nextPtr.additional != undefined) {
            lnext = (nextPtr.additional.length > 1) ? selector[0]+"&person_id="+nextPtr.additional: selector[0];
        } else {
            lnext = selector[0];
        }

        next = "<a href=\"?page="+pageName+"&arg="+lnext+"\" onclick=\"htLoadPage('"+pageName+"', 'html', '"+lnext+"', false); return false;\">"+nextPtr.name+"</a>";
    }

    var rowClass = (bgColor == "#FFFFFF") ? " class=\"ht_nav_white\"" : "";
    var navigation = "<tr"+rowClass+" style=\"background-color: "+bgColor+";\"><td>"+prev+"</td> <td><a href=\"?page="+index+"\" onclick=\"htLoadPage('"+index+"','html', '', false); return false;\"><span>"+idxName+"</span></td><td>"+next+"</td></tr>";

    return navigation;
}

function htBuildNavigation(index, currentIdx, initialBgColor)
{
    var urlParams = new URLSearchParams(window.location.search);
    if (!urlParams.has('arg')) {
        return null;
    }

    var arg = urlParams.get('arg');

    var idx = htSelectIndexMap(index);

    var ptr = idx.get(arg);
    if (ptr == undefined) {
        return "";
    }

    var idxName = htSelectIndexName(index);
    // htUpdateNavigationTitle(currentIdx, ptr.name, idxName);
    var navigation = htBuildNavigationSteps(ptr, idx, index, idxName, initialBgColor);

    if (loadedIdx.length == 1) {
        return navigation;
    }

    var end = ptr.total+2;
    for (let i = 0; i < end; i++) {
        var j = ptr.total+1;
        var next = arg+":"+j;
        ptr = idx.get(next);
        if (ptr == undefined) {
            break;
        }
        // htUpdateNavigationTitle(j+1, ptr.name, idxName);
        navigation += htBuildNavigationSteps(ptr, idx, index, idxName, initialBgColor);
    }

    return navigation;
}

var htPendingIndexes = [];
var htNavigationRetry = null;
var htNavigationRetryChecks = 0;

// Independent guard that confirms the navigation placeholders that are already
// present in the page actually received the built menu. The retry loop above
// only tracks indexes that are still in flight, so it can stop before the
// navigation placeholders exist in the DOM (or before a late index is written).
// This checker keeps re-writing until the menu is present in every placeholder.
var htNavigationCheckTimer = null;
var htNavigationCheckAttempts = 0;

function htWriteNavigation()
{
    // Write the navigation with whatever indexes have already been received.
    // htWriteNavigationInternal() only renders rows whose index maps are
    // populated, so this is safe to call before, during, and after the index
    // fetches complete. Each index arrival (see htLoadIndex) re-invokes this
    // function, completing the table incrementally as the server delivers the
    // indexes.
    htWriteNavigationInternal();

    // Indexes are still arriving from the server. Keep a lightweight re-write
    // loop active while any index is still pending so a late arrival is
    // reflected even if a code path missed the completion callback. The loop
    // stops as soon as every requested index has been received.
    if (htPendingIndexes.length > 0) {
        if (htNavigationRetry == null) {
            htNavigationRetryChecks = 0;
            htNavigationRetry = setInterval(function() {
                htNavigationRetryChecks++;
                if (htPendingIndexes.length == 0 || htNavigationRetryChecks >= 100) {
                    clearInterval(htNavigationRetry);
                    htNavigationRetry = null;
                    return;
                }
                htWriteNavigationInternal();
            }, 150);
        }
    } else if (htNavigationRetry != null) {
        clearInterval(htNavigationRetry);
        htNavigationRetry = null;
    }

    htCheckNavigationBuilt();
}

function htNavigationMenuBuilt()
{
    var menus = $(".dynamicNavigation");
    if (menus.length == 0) {
        return false;
    }

    var built = true;
    menus.each(function() {
        if ($(this).find("table.book_navigation").length == 0) {
            built = false;
            return false;
        }
    });

    return built;
}

function htCheckNavigationBuilt()
{
    if (htNavigationCheckTimer != null) {
        return;
    }

    // Nothing to wait for: the page has no navigation placeholder, no loaded
    // index, and no index still being fetched.
    if ($(".dynamicNavigation").length == 0 && loadedIdx.length == 0 && htPendingIndexes.length == 0) {
        return;
    }

    htNavigationCheckAttempts = 0;
    htNavigationCheckTimer = setInterval(function() {
        htNavigationCheckAttempts++;

        if (htNavigationMenuBuilt() || htNavigationCheckAttempts >= 40) {
            clearInterval(htNavigationCheckTimer);
            htNavigationCheckTimer = null;
            return;
        }

        htWriteNavigationInternal();
    }, 250);
}

function htWriteNavigationInternal()
{
    if (loadedIdx.length == 0) {
        return;
    }

    htBindNavigationHover();

    var sortedIdx;
    if (htIndexesOrder.length > 0) {
        sortedIdx = htIndexesOrder.filter(function(idx) {
            return loadedIdx.includes(idx);
        });
    } else {
        sortedIdx = loadedIdx.slice();
    }

    var navigation = "<p><table class=\"book_navigation\"><tr><th colspan=\"3\" style=\"background-color: #FFFFE0;\">"+keywords[132]+"</th></tr><tr style=\"background-color: #FFFFE0;\"><td><span>"+keywords[56]+"</span></td> <td> <span>"+keywords[57]+"</span> </td> <td><span>"+keywords[58]+"</span></td></tr>";
    for (const i in sortedIdx) {
        navigation += htBuildNavigation(sortedIdx[i], i, "#FFFFFF");
    }
    navigation += "</table></p>";
    $(".dynamicNavigation").attr('data-after-content', keywords[132]);
    $(".dynamicNavigation").each(function() {
        $(this).html(navigation);
    });
}

var htLastImgSrcPrefix = null;

function htFillPIXQRCode(id, size) {
    var $element = $(id);
    var htImgSrcPrefix = htGetImgSrcPrefix();

    if ($element.is(':empty')) {
        $('<img>', {
            src: htImgSrcPrefix + 'images/HistoryTracers/qrcodePix.png'
        }).css({
            width: size,
            maxWidth: '100%',
            height: 'auto'
        }).appendTo($element);
        htLastImgSrcPrefix = htImgSrcPrefix;
    } else if (htImgSrcPrefix !== htLastImgSrcPrefix) {
        $element.find('img').attr('src', htImgSrcPrefix + 'images/HistoryTracers/qrcodePix.png');
        htLastImgSrcPrefix = htImgSrcPrefix;
    }
}

// keywords[52] ends with "or PIX using the QR code:" — place the same QR
// image used in the side bar right after that note in the main content.
function htEnsureContentPIXQRCode() {
    var $sn = $("#family_common_sn");
    if ($sn.length === 0) {
        return;
    }
    if ($("#htPixQRCode").length > 0) {
        return;
    }
    var $host = $sn.closest("p");
    if ($host.length === 0) {
        $host = $sn;
    }
    $host.after('<p><center><div id="htPixQRCode"></div></center></p>');
    htFillPIXQRCode("#htPixQRCode", "200px");
}

function htFillFamilyCommonSN() {
    var $sn = $("#family_common_sn");
    if ($sn.length === 0 || typeof keywords === 'undefined' || !keywords || keywords.length <= 52) {
        return;
    }
    $sn.html(keywords[52]);
    htEnsureContentPIXQRCode();
}

function htFillDivAuthorsContent(target, lastUpdate, authors, reviewers) {
    if (lastUpdate <= 0 || !target) {
        return;
    }

    if ($("#paper-date").length > 0) {
        return;
    }

    const $target = $(target);
    const localLang = $("#site_language").val();
    const localCalendar = $("#site_calendar").val();

    const formattedDate = htConvertDate(localCalendar, localLang, lastUpdate);

    let content = `
        <p>
            <div id="paper-title" class="paper-title-style">
                <div id="paper-date" class="paper-date-style">
    `;

    if (keywords) {
        content += `${keywords[34]} : ${authors}.<br />`;
        content += `${keywords[36]} : ${reviewers}.<br />`;
        content += `${keywords[33]} : ${formattedDate}.`;
    }

    content += `
                </div>
                <div id="paper-print" class="paper-print-style">
                    <a href="#" class="fa-solid fa-print" onclick="htPrintContent('#header', '#page_data'); return false;"></a>
                </div>
            </div>
            <br />
            <i>${keywords[24]} ${keywords[38]}</i>
        </p>
    `;

    $target.append(content);
}

function htLoadPageMountURL(page, arg, dir)
{
    const baseUrl = "lang/";

    if (page == "lang_list") {
        return baseUrl+page+".json";
    } else if (page == "img_options") {
        return "images/"+page+".json";
    }

    let lang = $("#site_language").val();
    if (!lang) {
        lang = htDetectLanguage();
    }

    let url = baseUrl;

    if (arg === "source") {
        url += `${arg}s/`;
    } else {
        url += `${lang}/`;
    }

    if (dir && dir.length > 0) {
        url += `${dir}/`;
    }

    url += `${page}.json`;

    return url;
}

function htOverwriteHTDateWithText(text, localDate, localLang, localCalendar) {
    if (!localDate || !Array.isArray(localDate) || localDate.length === 0) {
        return text;
    }

    if (typeof text !== 'string' || !localLang || !localCalendar) {
        return text;
    }

    let result = text;
    for (let i = 0; i < localDate.length; i++) {
        const dateReplacement = htMountSpecificDate(localDate[i], localLang, localCalendar);
        result = result.replace(`<htdate${i}>`, dateReplacement);
    }

    return result;
}

function htGetTextWithDateReplacements(localObj, localLang, localCalendar) {
    if (localObj.date_time) {
        return htOverwriteHTDateWithText(localObj.text, localObj.date_time, localLang, localCalendar);
    } else if (localObj.fill_dates) {
        return htOverwriteHTDateWithText(localObj.text, localObj.fill_dates, localLang, localCalendar);
    }
    return localObj.text || '';
}

// Replaces <htciteN> placeholders with the corresponding source links.
function htApplySourceLinks(text, sources, localLang, localCalendar) {
    if (!sources || sources.length === 0 || typeof text !== 'string') {
        return text;
    }

    var citeSources = " (";
    for (const i in sources) {
        var searchFor = "<htcite"+i+">";
        var pos = text.search(searchFor);
        var fcnt = htFillHistorySourcesSelectFunction(sources[i].type);
        var dateText = "";
        if (sources[i].date != undefined && sources[i].date.year.length > 0) {
            dateText = ", "+htMountSpecificDate(sources[i].date, localLang, localCalendar);
        } else if (sources[i].date_time != undefined && sources[i].date_time.year.length > 0) {
            dateText = ", "+htMountSpecificDate(sources[i].date_time, localLang, localCalendar);
        }

        var pageText = "";
        if (sources[i].page != undefined && sources[i].page.length > 0) {
            pageText = ", "+sources[i].page;
        }
        var appendText = "<a href=\"#\" onclick=\"htCleanSources(); "+fcnt+"('"+sources[i].uuid+"'); return false;\"><i>"+sources[i].text+dateText+pageText+"</i></a>";
        if (pos < 0) {
            if (i != 0 && citeSources.length > 2) {
                citeSources += " ; ";
            }
            citeSources += appendText;
        } else {
            text = text.replace(searchFor, appendText);
        }
    }
    if (citeSources.length > 2) {
        text += citeSources+ ")";
    }
    return text;
}

// Formats a content text object and resolves its date and citation placeholders.
function htParagraphFromObject(localObj, localLang, localCalendar) {
    if (!localObj || typeof localObj !== 'object') {
        return '<p></p>';
    }

    const format = localObj.format || 'html';

    let originalText = htGetTextWithDateReplacements(localObj, localLang, localCalendar);

    let formattedText = htFormatText(originalText, format, localObj.isTable);
    let text = (format === 'html' ? '<p>' + formattedText : formattedText);

    if (localObj.source != undefined && localObj.source != null) {
        text = htApplySourceLinks(text, localObj.source, localLang, localCalendar);
    }
    text += (localObj.PostMention) ? localObj.PostMention : "";
    text += "</p>";
    return text;
}

// HTML of one entry of the vector "common" (introduction of a family tree)
function htCommonEntryHtml(commonObj, localLang, localCalendar) {
    const commonText = (typeof commonObj === "string") ? commonObj : htParagraphFromObject(commonObj, localLang, localCalendar);

    if (commonText.indexOf("<math") >= 0) {
        return "<table style=\"margin: 0 auto;\"><tr><td>" + commonText + "</td></tr></table>";
    }
    return commonText;
}

// Pages of the introduction in the book of a family tree. An entry of "common"
// with the optional field "section" (name of the link) starts a new page, which
// goes on until the next entry with this field. Entries before the first one
// belong to the first page. Without the field, the introduction is one page.
function htIntroductionPages(common, introLabel) {
    if (!Array.isArray(common) || common.length === 0) {
        return [];
    }

    var pages = [];
    var before = [];
    common.forEach(function(entry) {
        if (entry && entry.section) {
            pages.push({ id: "introduction-" + (pages.length + 1), name: entry.section, entries: before.concat([entry]) });
            before = [];
        } else if (pages.length > 0) {
            pages[pages.length - 1].entries.push(entry);
        } else {
            before.push(entry);
        }
    });

    return (pages.length > 0) ? pages : [{ id: "introduction", name: introLabel, entries: common }];
}

//
//    Scientific Method Game Section
//

function htFillSMGameData(data) {
    if (data == undefined || data.content.length == 0) { 
        return;
    }

    var x = document.getElementsByClassName("htSlide");
    if (x.length != 0) {
        $(".htSlide").remove();
    }

    var requestType = opt0ac0098b.requestType;
    var table = data.levels;
    if (table != undefined && requestType == "splash" && $("#smGameMenu").length == 0) {
        $(opt0ac0098b.target).append("<div class=\"htSlideGameMenu htSlideGameMenuHidden\" id=\"smGameMenu\"></div> <div id=\"smGameScore\" class=\"htSlideGameScore htSlideGameMenuHidden\"><b>"+keywords[70]+"<span id=\"currentSMScore\">0</span></b></div> <div class=\"htSlideGameTextBottom smGameTextSize htSlideGameMenuHidden\" id=\"smGameDesc\"></div> <div id=\"smGamePlay\"><i class=\"fa-solid fa-play htSlidePlayGame\" onclick=\"htStartSMGame();\"></i></div>");
        for (const i in table) {
            if (table[i].type == undefined) {
                continue;
            } else if (table[i].type == "topLevel") {
                $("#smGameMenu").append("<p class=\"smGameTextSize\"><b>"+table[i].name+"</b>: "+table[i].desc+"</p><p><ul id=\""+table[i].id+"\"></ul></p>");
            } else if (table[i].type == "level") {
                if ($("#"+table[i].target).length > 0) {
                    $("#"+table[i].target).append("<li class=\"menu\"> <span class=\" smGameTextSize\"><a href=\"javascript:void(0);\" onclick=\"htLoadPageV1('"+table[i].loadID+"', 'json', '', 'false', 'smGame', '');\">"+table[i].name+"</a>: "+table[i].desc+"</span></li>");
                }
            }
        }

        var imgIndex = htGetRandomArbitrary(0, htGameImages.length - 5);
        var htImgSrcPrefix = htGetImgSrcPrefix();
        $(opt0ac0098b.target).append("<p class=\"desc\"><img class=\"imgGameSizeWithOpacity\" src=\""+htImgSrcPrefix+"images/"+htGameImages[imgIndex]+"\"><br />"+keywords[71]+" "+htGameImagesLocation[imgIndex]+".</p>");
    }

    smGame = [];
    var table = data.content;
    var extClassText = (requestType == "splash") ? "htSlideGameTextCenter": "htSlideGameTextTopCenter";
    var counter = -1;
    for (const i in table) {
        var classText;
        if (table[i].position != undefined) {
            switch (table[i].position) {
                case "center":
                    classText = "htSlideGameTextCenter";
                    break;
                case "topCenter":
                    classText = "htSlideGameTextTopCenter";
                    break;
                default:
                    classText = "htSlideGameTextTop";
            }
        } else {
            classText = extClassText;
        }

        var useText = "";
        var localLang = $("#site_language").val();
        var localCalendar = $("#site_calendar").val();
        if (table[i].text != undefined) {
            if (table[i].text.constructor === vectorConstructor) {
                var rows = table[i].text;
                for (const j in rows) {
                    var commonText = (rows[j].constructor === stringConstructor) ? rows[j] : htParagraphFromObject(rows[j], localLang, localCalendar);
                    if (table[i].paragraphClass != undefined) {
                        commonText = commonText.replace(/<p>/g, "<p class=\""+table[i].paragraphClass+"\">");
                    }
                    useText += commonText;
                }
            } else {
                useText = table[i].text;
            }
        }

        var useDesc = null;
        if (table[i].desc != undefined) {
            if (table[i].desc.constructor === vectorConstructor) {
                var rows = table[i].desc;
                useDesc = "";
                for (const j in rows) {
                    useDesc += rows[j];
                }
            } else {
                useDesc = table[i].desc;
            }
        }

        smGame.push({"desc" : useDesc, "prev" : table[i].prev, "next" : table[i].next, "jumpTo" : table[i].jumpTo, "score" : table[i].score, "answer" : table[i].answer, "audio" : table[i].audio, "played": false});
        $(opt0ac0098b.target).append("<div class=\"htSlide\" id=\""+table[i].id+"\"><div class='"+classText+"'>"+useText+"</div>");
        counter++;
    }
    opt0ac0098b.maxID = counter;

    x = document.getElementsByClassName("htSlide");
    if (requestType != "splash") {
        if ($("#smGameNext").length == 0) {
            $(opt0ac0098b.target).append("<div id=\"smGameNext\"><i class=\"fa-solid fa-chevron-right htSlideNextGame\" onclick=\"htPlusSMGameDivs(1);\"></i></div> <div id=\"smGamePrev\"><i class=\"fa-solid fa-chevron-left htSlidePrevGame htSlideGameMenuHidden\" onclick=\"htPlusSMGameDivs(-1);\"></i></div> <div id=\"smGameLike\"><i class=\"fa-solid fa-thumbs-up htSlideLikeGame\" onclick=\"htSMCheckAnswer(1);\"></i></div> <div id=\"smGameUnlike\"><i class=\"fa-solid fa-thumbs-down htSlideUnlikeGame\" onclick=\"htSMCheckAnswer(0);\"></i></div> <div id=\"smGameAudioContainer\"><audio id=\"smGameAudioPlayer\" controls preload=\"auto\"></audio> <label><input type=\"checkbox\" id=\"smGameAutoPlay\" checked> Auto-play</label></div>");
            $("#smGameLike").addClass("htSlideGameMenuHidden");
            $("#smGameUnlike").addClass("htSlideGameMenuHidden");
            $("#currentSMScore").html(totalSMScore);
        } else { 
            $("#smGameNext").removeClass("htSlideGameMenuHidden");
            $("#smGamePrev").removeClass("htSlideGameMenuHidden");
        }
        $("#smGameMenu").addClass("htSlideGameMenuHidden");

        if ($("#smGameScore").hasClass("htSlideGameMenuHidden")) {
            $("#smGameScore").removeClass("htSlideGameMenuHidden");
        }

        htShowSlideDivs(x, 0);

        var audioPlayer = document.getElementById('smGameAudioPlayer');
        if (audioPlayer) {
            if (smGame.length > 0 && smGame[0].audio != undefined && smGame[0].audio != null && smGame[0].audio.length > 0) {
                audioPlayer.src = smGame[0].audio;
                audioPlayer.load();
                if ($("#smGameAutoPlay").is(":checked")) {
                    audioPlayer.play().catch(function(e) {});
                }
            } else {
                audioPlayer.pause();
                audioPlayer.removeAttribute('src');
            }
        }
    } else {
        if (smGameTimeoutID != 0) {
            clearTimeout(smGameTimeoutID);
            smGameTimeoutID = 0;
        }
    }

    $('table').each(function() {
        if (!$(this).hasClass('book_navigation')) {
            $(this).addClass('three_table_bg');
        }
    });
}


//
//    Atlas Section
//

function htModifyAtlasIndexMap(id, updateURL) {
    if (!id) {
        return;
    }
    $("#atlasindex option[value="+id+"]").prop('selected', true);

    // The initial atlas fill must not rewrite the address: changing the URL
    // while the page renders makes search engines treat the requested URL as
    // a redirect. User navigation (previous/next map) still updates it.
    if (updateURL !== false) {
        var myURL = '?page=atlas&atlas_page='+id;
        window.history.replaceState(null, null, myURL);
    }
    $("#atlas").val(id);
    $("#atlasindex").val(id);
}

function htFormatText(text, format, table) {
    if (format == "html") {
        return text;
    }

    var converter = new showdown.Converter();
    if (table != undefined && table == true || table == 1) {
        converter.setOption('tables', true);
    }
    var html = converter.makeHtml(text);

    if (html.length < 4 ) {
        return html;
    }
    var htmlTest = html.substring(html.length - 4);

    return (htmlTest == "</p>") ? html.substring(0, html.length - 4 ) : html;
}

function htSelectAtlasMap(id) {
    if (!id || id.length == 0) {
        return;
    }

    var vector = htAtlas.get(id);
    var author = "";
    if (vector.author) {
        if (vector.author == "HTMW" || vector.author.length == 0) {
            author = keywords[82];
        } else {
            author = vector.author;
        }
    }

    var formattedText =  vector.text;

    if (vector.format == undefined || vector.format == "html") {
        formattedText = "<p>"+formattedText+"</p>";
    }

    var prevIdx = "&nbsp;";
    if (vector.prev) {
        var prevMap = htAtlas.get(vector.prev);
        if (prevMap) {
            prevIdx = prevMap.name;
        }
    }

    var nextIdx = "&nbsp;";
    if (vector.next) {
        var nextMap = htAtlas.get(vector.next);
        if (nextMap) {
            nextIdx = nextMap.name;
        }
    }

    if (vector.audio) {
        if ($("#htaudio").length) {
            let obj = [ { "url": vector.audio, "external": true, "spotify": false } ];
            htAddAudio(obj);
        }
    }

    var htImgSrcPrefix = htGetImgSrcPrefix();
    var text = (vector.image.length > 0) ? "<p class=\"desc\"><img id=\"atlasimg\" src=\""+htImgSrcPrefix+vector.image+"\" class=\"imgcenter\" onclick=\"htImageZoom('atlasimg', '-35%')\" />"+keywords[81]+" 1: "+author+".</p>"+formattedText : formattedText;
    var prevText = (vector.prev) ? "<a href=\"javascript:void(0);\" onclick=\"htSelectAtlasMap('"+vector.prev+"'); htModifyAtlasIndexMap('"+vector.prev+"');\">"+prevIdx+"</a>" : "&nbsp;";
    var nextText = (vector.next) ? "<a href=\"javascript:void(0);\" onclick=\"htSelectAtlasMap('"+vector.next+"'); htModifyAtlasIndexMap('"+vector.next+"');\">"+nextIdx+"</a>" : "&nbsp;";
    text += "<p><hr /></p><p><div style=\"width: 50%; float: left; font-weight: bold;\">"+keywords[56]+"<br />"+prevText+"</div><div style=\"width: 50%; float: right; font-weight: bold; text-align: right;\">"+keywords[58]+"<br />"+nextText+"</div></p><p>&nbsp;</p>";
    $("#rightcontent").html(text);
    htCallFillPIXQRCode();
}

function htFillAtlas(data) {
    if (data.atlas.length == 0) {
        return;
    }

    htAtlas.clear();

    var localAtlas = data.atlas;
    const localLang = $("#site_language").val();
    const localCalendar = $("#site_calendar").val();
    var firstIdx = "";
    var prevIdx = undefined;
    var idx = $("#atlas").val();
    for (i in localAtlas) {
        var item = localAtlas[i];
        if (i == 0) {
            firstIdx = item.uuid;
            if (idx.length == 0) {
                $("#atlas").val(item.uuid);
                idx = item.uuid;
            }
        } else {
            var prevMap = htAtlas.get(prevIdx);
            if (prevMap) {
                prevMap.next = item.uuid;
            }
        }

        var text = "";
        for (const j in item.text) {
            var localObj = item.text[j];
            text += htParagraphFromObject(localObj, localLang, localCalendar);
        }
        var author = (item.author != undefined && item.author.length > 0) ? item.author : null ;
        var isTable = (item.isTable != undefined) ? item.isTable : false ;
        var format = (item.format != undefined) ? item.format : "html" ;
        htAtlas.set(item.uuid, {"name": item.index, "image" : item.image, "author": author, "audio": item.audio, "text" : text, "format": format, "isTable": isTable, "prev": prevIdx, "next": undefined});

        var showIdx = parseInt(i) + 1;
        var o = new Option(showIdx+". "+item.index, item.uuid);
        $("#atlasindex").append(o);
        prevIdx = item.uuid;
    }

    // The first fill happens while the page is being rendered, so the address
    // must stay exactly as requested. Later fills (language/calendar reloads
    // and in-app navigation) keep the URL in sync with the selected map.
    if (window.htAtlasURLInitialized) {
        htModifyAtlasIndexMap(idx);
    } else {
        window.htAtlasURLInitialized = true;
        htModifyAtlasIndexMap(idx, false);
    }
    htSelectAtlasMap(idx);
}

function htProccessData(data, optional) {
    if (data.type == undefined) {
        return false;
    }

    switch (data.type) {
        case "sm_game":
            htFillSMGameData(data);
            break;
    }

    if (data.date_time != undefined && data.date_time.constructor === vectorConstructor) {
        htFillHTDate(data.date_time);
    } else if (data.fill_dates != undefined && data.fill_dates.constructor === vectorConstructor) {
        htFillHTDate(data.fill_dates);
    }

    htFillFamilyCommonSN();

}

//
//    Load Page Section
//

function htOnlyLoadHtml(appendPage, page, ext, unixEpoch) {
    primarySourceMap.clear();
    refSourceMap.clear();
    holyRefSourceMap.clear();
    smSourceMap.clear();

    var additional = (appendPage.length == 0) ? '&' : appendPage+'&';
    $("#header").html("");
    $("#page_data").load("bodies/"+page+"."+ext+"?load="+additional+'nocache='+unixEpoch);
}

function htLoadPageV1(page, ext, arg, reload, dir, optional) {
    $("#messages").html("&nbsp;").hide();
    extLatexIdx = 0;

    $("#loading_msg").show();
    $("#header").removeClass();
    $("#header").removeAttr("style");
    $("#header").addClass("top-bar-inside-left");

    var URL = htLoadPageMountURL(page, arg, dir);
    var unixEpoch = Date.now();
    $.ajax({
        type: 'GET',
        url: URL,
        contentType: 'application/json; charset=utf-8',
        data: 'nocache='+unixEpoch,
        async: true,
        dataType: 'json',
        success: function(data) {
            if (data.length == 0) {
                $("#loading_msg").hide();
                return false;
            }

            if (data.version == undefined || data.version == null) {
                return false;
            }

            if (htIsIndexLoaded(data.index) == false) {
                htLoadIndex(data, arg, page);
            }

            htLoadSources(data, arg, page);

            if (data?.header?.length) {
                $("#header").html(data.header);
            }

            htProccessData(data, optional);

            htCallFillPIXQRCode();

            if (arg != source) {
                htEnableEdition();
            }

            return false;
        },
    });
}

function htCallFillPIXQRCode() {
    if ($("#htPixQRCode").length > 0 ) {
        htFillPIXQRCode("#htPixQRCode", "200px");
    }

    if ($("#htPixSideQRCode").length > 0 ) {
        htFillPIXQRCode("#htPixSideQRCode", "25%");
    }
}

window.addEventListener('load', function() {
    htCallFillPIXQRCode();
});

// Keep the canonical link in sync with the page rendered by the SPA. Only the
// page and arg parameters identify content; presentation preferences (lang,
// cal, font, rec) and tree selection (person_id) are dropped so every variant
// points to the same canonical URL listed in sitemap.xml.
function htUpdateCanonical() {
    var canonical = document.getElementById("htCanonical");
    if (!canonical) {
        return;
    }
    var base = "https://www.historytracers.org/";
    var url = base;
    try {
        var params = new URLSearchParams(window.location.search);
        var page = params.get("page");
        var arg = params.get("arg");
        // The homepage renders the "main" content and is also reachable as
        // ?page=class_content&arg=main. Keep its canonical on "/".
        if (page === "class_content" && arg === "main") {
            url = base;
        } else if (page) {
            url = base + "?page=" + encodeURIComponent(page);
            if (arg && (page === "class_content" || page === "tree")) {
                url += "&arg=" + encodeURIComponent(arg);
            }
        }
    } catch (error) {
        return;
    }
    canonical.setAttribute("href", url);
    // The Markdown alternate and the homepage WebPage JSON-LD node describe
    // only the homepage; drop them when another page is displayed and put
    // them back when the navigation returns to the homepage.
    if (url !== base) {
        if (typeof window.htRemoveHomepageSignals === "function") {
            window.htRemoveHomepageSignals();
        }
    } else if (typeof window.htRestoreHomepageSignals === "function") {
        window.htRestoreHomepageSignals();
    }
}

// Homepage description from the static head, restored when the SPA returns to
// the homepage.
var htHomepageDescription = null;

// Plain text without HTML tags. Tags are removed until the text no longer
// changes, because a single pass can rebuild a tag from its pieces (e.g.
// "<scr<b>ipt>"), and any remaining "<" or ">" is dropped, so the result never
// contains markup.
function htStripTags(text, replacement) {
    var previous;
    do {
        previous = text;
        text = text.replace(/<[^>]*>/g, replacement);
    } while (text !== previous);
    return text.replace(/[<>]/g, "");
}

// Plain text of the first paragraph of real prose in a content JSON, used as
// the page description. Paragraphs with dates (<htdateN>) are skipped because
// the date depends on the calendar chosen by the reader.
function htFirstParagraph(data) {
    var blocks = [];
    var groups = [];
    var prerequisites = [];
    // Prerequisite sections repeat the same recommendation on many pages, so
    // they are used only when no other section has prose.
    if (Array.isArray(data.content)) {
        for (var c = 0; c < data.content.length; c++) {
            if (!data.content[c]) {
                continue;
            }
            if (/prerequisites/i.test(data.content[c].id || "")) {
                prerequisites.push(data.content[c].text);
            } else {
                groups.push(data.content[c].text);
            }
        }
    }
    if (Array.isArray(data.common)) {
        groups.push(data.common);
    }
    if (Array.isArray(data.families) && data.families.length > 0) {
        groups.push(data.families[0].history);
    }
    groups = groups.concat(prerequisites);
    for (var i = 0; i < groups.length; i++) {
        if (!Array.isArray(groups[i])) {
            continue;
        }
        for (var j = 0; j < groups[i].length; j++) {
            if (groups[i][j] && typeof groups[i][j].text === "string") {
                blocks.push(groups[i][j].text);
            }
        }
    }

    for (var k = 0; k < blocks.length; k++) {
        var paragraphs = blocks[k].split(/\n\s*\n|<\/p>|<br\s*\/?>/i);
        for (var p = 0; p < paragraphs.length; p++) {
            var text = paragraphs[p];
            if (/<htdate\d+>/.test(text) || /^\s*#/.test(text) || /^\s*[-*|]/.test(text)) {
                continue;
            }
            text = text.replace(/<h[1-6][^>]*>[\s\S]*?<\/h[1-6]>/gi, " ")
                       .replace(/\(\s*<htcite\d+>[^)]*\)/g, "")
                       .replace(/<htcite\d+>/g, "");
            text = htStripTags(text, " ")
                       .replace(/[*_`]/g, "")
                       .replace(/\s+/g, " ")
                       .replace(/\s+([.,;:)])/g, "$1")
                       .trim();
            if (text.length >= 60) {
                return text;
            }
        }
    }
    return "";
}

// Give every content page its own meta description. Without it every page
// keeps the homepage description, one of the signals that makes search engines
// group content pages as duplicates of another page.
function htUpdateMetaDescription(data) {
    var meta = document.querySelector('meta[name="description"]');
    if (!meta) {
        return;
    }
    if (htHomepageDescription === null) {
        // The static pages (src/publisher/pages.go) start with their own
        // description and keep the one of the homepage in this attribute.
        htHomepageDescription = meta.getAttribute("data-home-description") || meta.getAttribute("content") || "";
    }
    var canonical = document.getElementById("htCanonical");
    if (!data || !canonical || canonical.getAttribute("href") === "https://www.historytracers.org/") {
        meta.setAttribute("content", htHomepageDescription);
        return;
    }

    var desc = htFirstParagraph(data);
    var title = (typeof data.title === "string") ? htStripTags(data.title, "").trim() : "";
    if (title.length > 0) {
        desc = (desc.length > 0) ? title + ": " + desc : title + " - History Tracers";
    }
    if (desc.length === 0) {
        meta.setAttribute("content", htHomepageDescription);
        return;
    }
    if (desc.length > 160) {
        desc = desc.substring(0, 157);
        var cut = desc.lastIndexOf(" ");
        if (cut > 100) {
            desc = desc.substring(0, cut);
        }
        desc = desc.replace(/[\s.,;:]+$/, "") + "...";
    }
    meta.setAttribute("content", desc);
}

// Whether the current address already identifies the requested page. When it
// does, the SPA must leave the URL untouched: changing the URL while the page
// is being rendered makes search engines treat the requested URL as a
// redirect. Presentation parameters (lang, cal, font, rec) are ignored on
// purpose, so they survive the initial render.
function htURLMatchesPage(page, arg) {
    var params;
    try {
        params = new URLSearchParams(window.location.search);
    } catch (error) {
        return false;
    }
    if (params.get("page") !== page) {
        return false;
    }
    var parts = (arg || "").split("&person_id=");
    if (parts.length === 2) {
        return (params.get("arg") || "") === parts[0] &&
            (params.get("person_id") || "") === parts[1];
    }
    return (params.get("arg") || "") === (arg || "") && !params.has("person_id");
}

// Return the arg (with "&person_id=" when present) of the current address when
// it shows the given page, otherwise an empty string.
function htCurrentURLArg(page) {
    var params;
    try {
        params = new URLSearchParams(window.location.search);
    } catch (error) {
        return "";
    }
    if (params.get("page") !== page) {
        return "";
    }
    var arg = params.get("arg") || "";
    if (arg.length == 0) {
        return "";
    }
    var person = params.get("person_id") || "";
    return (person.length > 0) ? arg + "&person_id=" + person : arg;
}

function htLoadPage(page, ext, arg, reload) {
    $("#messages").html("&nbsp;").hide();
    $("#ht_index_latex").append("");
    extLatexIdx = 0;
    if (ext == "html") {
        // Keep the address bar as requested while the page is rendered. A
        // reload caused by a preference change still normalizes the URL.
        var isBareHome = false;
        try {
            isBareHome = !new URLSearchParams(window.location.search).has("page");
        } catch (e) {
        }
        var preserveURL = (reload !== true) &&
            (htURLMatchesPage(page, arg) ||
             (isBareHome && page === "class_content" && arg === "main"));
        switch(page) {
            case "tree":
            case "genealogical_map_list":
            case "class_content":
                // A reload (language or calendar change) must keep the current
                // selection: the address bar may carry a person_id set after the
                // page was loaded (see htSetCurrentLinkBasis), so prefer it.
                var currentURLArg = (reload == true) ? htCurrentURLArg(page) : "";
                if (currentURLArg.length > 0) {
                    arg = currentURLArg;
                    lastTreeLoaded.page = page;
                    lastTreeLoaded.arg = arg;
                } else if (reload == true && lastTreeLoaded.arg != null && lastTreeLoaded.arg.length > 0) {
                    arg = lastTreeLoaded.arg;
                } else {
                    lastTreeLoaded.page = page;
                    lastTreeLoaded.arg = arg;
                }

                var myURL = (arg != undefined && arg != null) ? '?page='+page+'&arg='+arg : '?page='+page;
                var smGameLevel = $("#ScientificGameLevel").val();
                if (smGameLevel != undefined && smGameLevel != null && smGameLevel.length > 0) {
                    myURL += '&level=' + smGameLevel;
                }
                genealogicalStats = htResetGenealogicalStats();

                if (!preserveURL) {
                    window.history.replaceState(null, null, myURL);
                }
                break;
            case "families":
                lastTreeLoaded.page = null;
                lastTreeLoaded.arg = null
                $("#loading").val("");
                $("#selector").val("");
            default:
                if (!preserveURL) {
                    window.history.replaceState(null, null, '?page='+page);
                }
                break;
        }

        htUpdateCanonical();

        $("#tree-source").html("");
        $("#tree-ref").html("");
        $("#tree-holy-ref").html("");
        $("#header").removeClass();
        $("#header").removeAttr("style");
        $("#header").addClass("top-bar-inside-left");
    }

    var pages = arg.split('&person_id=') ;
    var appendPage = "";
    if (pages.length != 2) {
        $("#loading").val(arg);
    } else {
        appendPage = pages[0];
        if (ext == "html") {
            $("#loading").val(pages[0]);
            $("#selector").val(pages[1]);
        }
    }

    if (ext != null && ext.length > 0 &&  ext == "html") {
        $("#html_loaded").val(page);
    }

    var URL = htLoadPageMountURL(page, arg, "");

    if (ext === "html") {
        htCurrentPage = page;
        htCurrentArg = arg;
        htAllowJsonLoad = true;
    } else if (ext === "json") {
        if (page === htCurrentPage && arg === htCurrentArg) {
            if (!htAllowJsonLoad) {
                return false;
            }
            htAllowJsonLoad = false;
        }
    }

    var unixEpoch = Date.now();
    if (ext === "html") {
        htOnlyLoadHtml(appendPage, page, ext, unixEpoch);
        if (page === "tree" && typeof htWriteNavigation !== "undefined") {
            setTimeout(function(){ htWriteNavigation(); }, 300);
            setTimeout(function(){ htWriteNavigation(); }, 1200);
        }

        return false;
    }

    $("#loading_msg").show();
    // Returning the jqXHR lets callers wait for configuration loads (for
    // example img_options) before rendering page content that depends on them.
    return $.ajax({
        type: 'GET',
        url: URL,
        contentType: 'application/json; charset=utf-8',
        data: 'nocache='+unixEpoch,
        async: true,
        dataType: 'json',
        success: function(data) {
            if (data.length == 0) {
                $("#loading_msg").hide();
                return false;
            }

            htLoadIndex(data, arg, page);

            htLoadSources(data, arg, page);

            htFillWebPage(page, data);

            return false;
        },
    });
}

function htFillClassWithText(className, text)
{
    $(className).each(function() { $(this).html( text ); });
}

function htDetectLanguage()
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

        var country = lang.substring(3).toUpperCase();
        llang =  lang.substring(0, 2).toLowerCase();
        lang = llang+'-'+country;
    }
    return lang;
}

function htMountSpecificDate(dateObj, localLang, localCalendar)
{
    var updateText = "";
    if (!dateObj || typeof dateObj !== 'object') {
        console.warn('htMountSpecificDate: Invalid dateObj parameter');
        return updateText;
    }

    switch (dateObj.type) {
        case "gregory":
            if (dateObj.day > 0) {
                updateText = htConvertGregorianDate(localCalendar, localLang, dateObj.year, dateObj.month, dateObj.day);
            } else {
                updateText = htConvertGregorianYear(localCalendar, dateObj.year);
            }
            break;
        case "unix":
            updateText = htConvertUnixDate(localCalendar, localLang, dateObj.epoch);
            break;
        case "julian":
            updateText = htConvertJulianDate(localCalendar, localLang, dateObj.day);
            break;
    }
    return updateText;
}

function htFillHTDate(vector)
{
    const localLang = $("#site_language").val();
    const localCalendar = $("#site_calendar").val();
    var j = 0;
    $(".htdate").each(function() {
        if (j >= vector.length) {
            return false;
        }
        var w = vector[j++];
        if (!w || typeof w !== 'object') {
            console.warn(`htFillHTDate: Invalid date object at index ${j - 1}`);
            return true; // Continue to next element
        }
        var updateText = htMountSpecificDate(w, localLang, localCalendar);
        $(this).html(updateText);
    });
}

// Fills a page element from a class/index content entry, applying citations.
function htFillStringOnPage(data, idx, page)
{
    const item = data.content?.[idx];
    if (!item) return;

    const localLang = $("#site_language").val();
    const localCalendar = $("#site_calendar").val();

    const isHtmlValueArray = Array.isArray(item.html_value);
    const hasHtmlValue = item.html_value && (isHtmlValueArray ? item.html_value.length > 0 : item.html_value.length > 0);

    let modifiedText = hasHtmlValue
        ? (isHtmlValueArray
            ? item.html_value.map(obj => htParagraphFromObject(obj, localLang, localCalendar)).join("")
            : item.html_value)
        : "";

    if (modifiedText && item.source && item.source.length > 0) {
        modifiedText = htApplySourceLinks(modifiedText, item.source, localLang, localCalendar);
    }

    // Handle special IDs
    if (item.id === "date_time") {
        htFillHTDate(item.text);
        return;
    }

    // Case 1: append if html_value exists and no target
    if (hasHtmlValue && !item.target) {
        $("#" + item.id).append(modifiedText);
        return;
    }

    // Case 2: determine text to fill
    let text = "";
    if (hasHtmlValue) {
        text = modifiedText;
    } else if (item.value !== undefined) {
        text = item.value;
    } else {
        return;
    }

    const $target = $("#" + item.id);
    if ($target.length > 0) {
        $target.html(text);
        return;
    }

    // Case 3: append to group-map for specific pages
    const allowedPages = [
        "families", "history", "literature", "words", "first_steps",
        "first_steps_menu", "first_steps_volume2", "sun_tzu_chess",
        "indigenous_who", "myths_believes", "math_games", "online_games", "texts", "text_game", "historical_game", "board_game",
        "historical_events", "biology", "physics", "chemistry",
        "philosophy", "atlas", "gallery", "shapes", "documentation"
    ];

    if (allowedPages.includes(page) && item.target) {
        $("#group-map").append(
            `<ul>
                <b><span id="${item.id}">${text}</span></b>
                <ol id="${item.target}"></ol>
            </ul><br />`
        );
    }
}

function htFillWebPage(page, data)
{
    // Content scripts define these entry points globally. Drop the previous
    // page's entry points before filling a new content page so a stale
    // htLoadContent() cannot run on, or rebind hooks of, a board that is no
    // longer on screen. Background loads (source files, language lists) must
    // not clear the hooks of the page that is still displayed.
    // "tree" is loaded in background by htFillFamilies(), while the scripts of
    // the family are still arriving.
    const isContentPage = data && page !== "tree" && (
        data.type === "class" ||
        data.type === "index" ||
        data.type === "atlas" ||
        data.type === "family_tree" ||
        data.type === "genealogy" ||
        (data.scripts && data.scripts.length > 0)
    );
    if (isContentPage) {
        window.htLoadContent = undefined;
        window.htLoadExercise = undefined;
        window.htCheckAnswers = undefined;
        window.htTriangleLoadContent = undefined;
        window.htSorobanLoadContent = undefined;
        window.checkCurrentStepPositive = undefined;
    }

    // Remove Family Book title when not on genealogy pages (it will be recreated in htFillFamilies)
    if (!data?.families) {
        $("#family-book-title").remove();
    }
    // Only the main file of a page has a title; shared files loaded with it
    // (e.g. the genealogy prerequisites) must not replace its title or description.
    // Legacy pages without a type (e.g. families, under_construction) are
    // recognized because they are the page on screen; background loads with a
    // title (the menu file "index") and source files never are.
    const isDisplayedPage = isContentPage || (page !== "" && page === htCurrentPage);
    if (isDisplayedPage && data?.title?.length) {
        $(document).prop("title", data.title);
        htUpdateMetaDescription(data);
    }

    // Header
    if (data?.header?.length) {
        $("#header").html(data.header);
    } else if (data?.nothing?.length) {
        // Used when a new language has been added
        $(document).prop("title", data.nothing);
        $("#header").html(data.nothing);
        return;
    }

     if (data?.common?.length) {
        const localLang = $("#site_language").val();
        const localCalendar = $("#site_calendar").val();

        data.common.forEach(commonObj => {
            $("#common").append(htCommonEntryHtml(commonObj, localLang, localCalendar));
        });
    }

    let last_update = data?.last_update ?? 0;
    if (Array.isArray(last_update)) {
        last_update = parseInt(last_update[0], 10);
    }
    const page_last_update = last_update;
    let page_authors = (keywords.length > 34 && keywords[35] && keywords[35].length > 0) ? keywords[35] : "Editors of History Tracers";
    let page_reviewers = (keywords.length > 36 && keywords[37] && keywords[37].length > 0) ? keywords[37] : "Reviewers of History Tracers";

    if (data?.authors != null) {
        if (Array.isArray(data.authors)) {
            const filtered = data.authors.filter(a => String(a).trim().length > 0);
            if (filtered.length > 0) page_authors = filtered.join(", ");
        } else if (String(data.authors).trim().length > 0) {
            page_authors = data.authors;
        }
    }
    if (data?.reviewers != null) {
        if (Array.isArray(data.reviewers)) {
            const filteredReviewers = data.reviewers.filter(r => String(r).trim().length > 0);
            if (filteredReviewers.length > 0) page_reviewers = filteredReviewers;
        } else if (String(data.reviewers).trim().length > 0) {
            page_reviewers = data.reviewers;
        }
    }

    if (Array.isArray(page_reviewers)) {
        const reviewersText = page_reviewers.join(", ");
        page_reviewers = reviewersText
            .replace(/CodeRabbit/g, keywords[144])
            .replace(/Qodo/g, keywords[146]);
    } else {
        page_reviewers = String(page_reviewers)
            .replace(/CodeRabbit/g, keywords[144])
            .replace(/Qodo/g, keywords[146]);
    }

    if ($("#extpaper").length && page_last_update > 0) {
        htFillDivAuthorsContent("#extpaper", page_last_update, page_authors, page_reviewers);
    }

    if (data?.header?.length) {
        $("#header").html(data.header);
    }

    if ($("#htaudio").length && data?.audio) {
        htAddAudio(data.audio);
    }

    if (data?.languages) {
        htUpdateIndexSelector(data.languages, "#site_language");
        htSyncLanguageButton();
        $("#loading_msg").hide();
        $(":focus").blur();
        return;
    }

    if (data?.lang_list) {
        htUpdateAvailableLanguages(data.lang_list);
        return;
    }

    if (data?.ht_local_images) {
        htLocalImgSrc = data.ht_local_images;
        htCallFillPIXQRCode();
        return;
    }

    if (data?.calendars) {
        htUpdateIndexSelector(data.calendars, "#site_calendar");
        htFitCalendarSelect();
        if (data.chinese_animals) chineseAnimals = data.chinese_animals;
        if (data.chinese_months) chineseMonths = data.chinese_months;
        if (data.chinese_stems) chineseStems = data.chinese_stems;
        if (data.chinese_branches) chineseBranches = data.chinese_branches;
        if (data.aymara_months) aymaraMonths = data.aymara_months;
        if (data.mapuche_months) mapucheMonths = data.mapuche_months;
        if (data.inca_months) incaMonths = data.inca_months;
        if (data.javanese_months) javaneseMonths = data.javanese_months;
        if (data.japanese_months) japaneseMonths = data.japanese_months;
        $("#loading_msg").hide();
        $(":focus").blur();
        return;
    }

    if (data?.themes) {
        htUpdateIndexSelector(data.themes, "#site_theme");
        data.themes.forEach(theme => {
            $("#" + theme.dir).html(theme.text);
        });
    }

    if (data?.families) {
        htFillFamilies(page, data);
    } else if (data?.keywords) {
        htFillKeywords(data.keywords);
        $("#loading_msg").hide();
    } else if (data?.math_keywords) {
        htFillMathKeywords(data.math_keywords);
        $("#loading_msg").hide();
    } else if (data?.type && data.version == 2) {
        if (data.type == "class") {
            htFillClassContentV2(data, page_last_update, page_authors, page_reviewers, data.index);
        } else if (data.type == "atlas") {
            htFillClassContentV2(data, page_last_update, page_authors, page_reviewers, null);

            if (data.atlas != undefined) {
                htFillAtlas(data);

                if (typeof htLoadContent !== "undefined") htLoadContent();
            }
        } else if (data.type == "index") {
            for (const i in data.content) {
                if (data.content[i].value == undefined || data.content[i].value == null) {
                    htFillStringOnPage(data, i, page);
                } else if (data.content[i].value_type == "group-list") {
                    if (data.content[i].id != undefined && data.content[i].id != null && data.content[i].id.length > 0 && data.content[i].desc != undefined && data.content[i].desc.length > 0) {
                        $("#"+data.content[i].id).html(data.content[i].desc);
                    }
                    htFillGroupList(data.content[i].value, data.content[i].target, data.content[i].page, data.content[i].date_time);
                } else if (data.content[i].value_type == "mixed-group-list") {
                    htFillMixedMapList(data.content[i].value, data.content[i].target, data.content[i].date_time);
                }
            }
        }
    } else {
        if ((data.gedcom != undefined || data.csv != undefined) && $("#files").length > 0) {
            var csvgedtxt = keywords[108]+"<p><ul>";
            if (data.csv != undefined) {
                csvgedtxt += "<li><a href=\""+data.csv+"\" target=\"_blank\">CSV</a>: "+keywords[109]+"</li>";
            }

            if (data.gedcom != undefined) {
                csvgedtxt += "<li><a href=\""+data.gedcom+"\" target=\"_blank\">GEDCOM</a>: "+keywords[110]+"</li>";
            }
            csvgedtxt += "</ul></p>"+keywords[111];
            $("#files").html(csvgedtxt);
        }

        for (const i in data.content) {
            if (data.content[i].value == undefined || data.content[i].value == null) {
                htFillStringOnPage(data, i, page);
                continue;
            }

            if (data.content[i].value.constructor === stringConstructor) {
                htFillStringOnPage(data, i, page);
            } else if (data.content[i].value.constructor === vectorConstructor && data.content[i].target != undefined) {
                if (data.content[i].value_type == undefined) {
                    continue;
                } else if (data.content[i].value_type == "family-list") {
                    var table = data.content[i].value;
                    htFillFamilyList(table, data.content[i].target);
                } else if (data.content[i].value_type == "group-list") {
                    if (data.content[i].id != undefined && data.content[i].id != null && data.content[i].id.length > 0 && data.content[i].desc != undefined && data.content[i].desc.length > 0) {
                        $("#"+data.content[i].id).html(data.content[i].desc);
                    }
                    htFillGroupList(data.content[i].value, data.content[i].target, data.content[i].page, data.content[i].date_time);
                } else if (data.content[i].value_type == "subgroup") {
                    htFillSubMapList(data.content[i].value, data.content[i].target);
                }
            } else if (data.content[i].value.constructor === vectorConstructor && data.content[i].id != undefined) {
                if (data.content[i].id != "date_time") {
                    for (const j in data.content[i].value) {
                        $("#"+data.content[i].id).append(data.content[i].value[j]);
                    }
                } else {
                    if (data.content[i].value.constructor === vectorConstructor) {
                        htFillHTDate(data.content[i].value);
                    }
                }
            }
        }

        if (data.date_time != undefined) {
            htFillHTDate(data.date_time);
        }

        if ($("#tree-sources-lbl").length > 0) {
            $("#tree-sources-lbl").html(keywords[5]);
        }

        if ($("#tree-references-lbl").length > 0) {
            $("#tree-references-lbl").html(keywords[6]);
        }

        if ($("#tree-holy_references-lbl").length > 0) {
            $("#tree-holy_references-lbl").html(keywords[7]);
        }

        if ($("#tree-sm-lbl").length > 0) {
            $("#tree-sm-lbl").html(keywords[75]);
        }

        if ($("#tree-description").length > 0) {
            $("#tree-description").html(" <p>"+keywords[52]+"</p>");
        }
    }

    if (data?.scripts?.length) {
        const promises = data.scripts.map(script => {
            return $.getScript(`js/${script}.js?v=${Date.now()}`);
        });
        $.when(...promises).done(() => {
            if (typeof htLoadContent !== "undefined") htLoadContent();
            if (typeof htSorobanLoadContent !== "undefined") htSorobanLoadContent();
            if (typeof htTriangleLoadContent !== "undefined") htTriangleLoadContent();
            if (typeof htLoadExercise !== "undefined") htLoadExercise();
            if (typeof htWriteNavigation !== "undefined") htWriteNavigation();
        });

        $("#btncheck").off("click").on("click", e => {
            e.preventDefault();
            if (typeof htCheckAnswers !== "undefined") htCheckAnswers();
        });

        $("#btnnew").off("click").on("click", e => {
            e.preventDefault();
            if (typeof htLoadExercise !== "undefined") htLoadExercise();
        });
    }

    htFillClassWithText(".htPrevText", keywords[56]);
    htFillClassWithText(".htTopText", keywords[57]);
    htFillClassWithText(".htNextText", keywords[58]);
    htFillClassWithText(".htIndexText", keywords[60]);

    const reflections = {
        "#family_common_sn": 52,
        "#htZoomImageMsg": 84,
        "#htChartMsg": 112,
        "#htAmericaAbyaYalaMsg": 85,
        "#htAgeMsg": 131,
        "#htImgCopyright": 83,
        "#htChinaZhongguo": 137,
        "#htJapanNipponNihonKoku": 139
    };

    for (const [selector, code] of Object.entries(reflections)) {
        if ($(selector).length) {
            if (selector === "#family_common_sn") {
                htFillFamilyCommonSN();
            } else {
                htAddTreeReflection(selector, code);
            }
        }
    }

    if (!$("#tree-common-stats").length) return false;

    const htmlFields = [
        "#tree-common-stats", "#statsDescription", "#genStatRow00", "#genStatRow01",
        "#genStatRow10", "#genStatRow20", "#genStatRow30", "#genStatRow40",
        "#genStatRow50", "#genStatRow60", "#genStatRow70", "#genStatRow80",
        "#genStatRow90", "#genStatRow100", "#genStatRow110"
    ];
    const labelIndexes = [61, 62, 63, 64, 5, 6, 7, 65, 66, 67, 68, 151, 152, 153, 154];

    htmlFields.forEach((selector, i) => {
        $(selector).html(keywords[labelIndexes[i]]);
    });

    // Each row shows the value of its own key (social media sources have no
    // row, so a positional mapping would shift the values).
    const htmlValues = {
        "#genStatRow11": "primary_src",
        "#genStatRow21": "reference_src",
        "#genStatRow31": "holy_src",
        "#genStatRow41": "families",
        "#genStatRow51": "people",
        "#genStatRow61": "marriages",
        "#genStatRow71": "children",
        "#genStatRow81": "real_people",
        "#genStatRow91": "hypothetical_people",
        "#genStatRow101": "real_relationships",
        "#genStatRow111": "hypothetical_relationships"
    };

    for (const [selector, key] of Object.entries(htmlValues)) {
        $(selector).html(genealogicalStats[key] || 0);
    }
}

//
//    Index Section
//

function htUpdateLoadedIdx(idx) {
    if (!loadedIdx.includes(idx)) {
        loadedIdx.push(idx);
    }
}

function htIsIndexLoaded(idx) {
    if (idx == null) {
        return true;
    }

    const test = Array.isArray(idx) ? idx :
                typeof idx === 'string' ? [idx] :
                null;

    if (!test) {
        return false;
    }

    return test.every(value => {
        const indexMap = htSelectIndexMap(value);
        return indexMap && Object.keys(indexMap).length > 0;
    });
}

function htFillTopIdx(idx, data, first)
{
    // Source files and other JSON payloads that are not actual index content
    // must not be registered as an index. Doing so would mark the index as
    // loaded while only the synthetic top entry exists, leaving the navigation
    // table without its data rows.
    if (!data || !Array.isArray(data.content)) {
        return;
    }

    // Remember the title of a real index page: it is the name shown by the
    // navigation table (e.g. "Universe" for physics.json) and must match the
    // heading of the page the navigation links back to.
    if (data.type === "index" && typeof data.title === "string" && data.title.length > 0) {
        htIndexTitles[first] = data.title;
    }

    htUpdateLoadedIdx(first);

    const localLang = $("#site_language").val();
    const localCalendar = $("#site_calendar").val();
    let prev = first;

    idx.set(first, {"prev" : first, "next" : undefined, "name" : keywords[57], "additional": undefined, "total": 0});
    for (const i in data.content) {
        if (data.content[i].html_value != undefined && data.content[i].html_value.length > 0 || data.content[i].value.constructor !== vectorConstructor || data.content[i].page == undefined) {
            continue;
        }

        var table = data.content[i].value;
        var name = "";
        for (const j in table) {
            var fillNext = idx.get(prev);
            var id = "";
            var additional = undefined;
            var theFirst = undefined;
            if (table[j].id.length > 0) {
                id = table[j].id;
                theFirst = idx.get(id);
            } else if (table[j].family_id.length) {
                id = table[j].family_id;
                theFirst = idx.get(id);

                if (table[j].person_id.length) {
                    additional = table[j].person_id;
                } else {
                    additional = "1";
                }
            }

            var counter = 0;
            if (theFirst != undefined) {
                counter = theFirst.total + 1;
                id += ":"+counter;
            }
            if (fillNext != undefined) {
                fillNext.next = id;
            }
            var show_text = table[j].name;
            if (first == "families") {
                var testing = show_text.search("\\(<htdate");
                if (testing > 0 && data.content[i].date_time != undefined) {
                    show_text = htOverwriteHTDateWithText(show_text, data.content[i].date_time, localLang, localCalendar);
                }
            }
            idx.set(id, {"prev" : prev, "next" : undefined, "name" : show_text, "additional": additional, "total": counter});
            prev = id;
        }
    }
}

function htRemovePendingIndex(indexName)
{
    htPendingIndexes = htPendingIndexes.filter(function(idx) {
        return idx != indexName;
    });
}

function htLoadIndex(data, arg, page)
{
    // Source files are loaded through htLoadPage(..., "source") and share the
    // page argument. They must never be interpreted as an index, otherwise a
    // page whose name matches an index (e.g. "first_steps") would register an
    // empty index and the navigation table would stay without rows.
    if (arg === "source") {
        return;
    }

    if (data != undefined && data.index != undefined) {
        if (data.index.constructor === vectorConstructor) {
            // Preserve the order in which the page declares its indexes so the
            // navigation table rows follow the declared sequence.
            htIndexesOrder = data.index.slice();
            for (const i in data.index) {
                var newData = { "index" : data.index[i] };
                htLoadIndex(newData, arg, page);
            }
            return;
        } else {
            if (data.index.length > 0 && !htPendingIndexes.includes(data.index)) {
                htPendingIndexes.push(data.index);
            }
        }
    }

    const pageConfig = {
        biology: htBiologyIdx,
        chemistry: htChemicalIdx,
        families: htFamilyIdx,
        first_steps: htFirstStepsIdx,
        first_steps_volume2: htFirstStepsVolume2Idx,
        sun_tzu_chess: htSunTzuChessIdx,
        history: htHistoryIdx,
        historical_events: htHistoricalEventsIdx,
        indigenous_who: htIndigenousWhoIdx,
        literature: htLiteratureIdx,
        words: htWordsIdx,
        math_games: htMathGamesIdx,
        text_game: htTextGameIdx,
        historical_game: htHistoricalGameIdx,
        board_game: htBoardGameIdx,
        myths_believes: htMythsBelievesIdx,
        physics: htPhysicsIdx,
        philosophy: htPhilosophyIdx,
        atlas: htAtlasIdx,
        shapes: htShapesIdx,
        gallery: htGalleryIdx,
        documentation: htDocumentationIdx
    };

    if (page && pageConfig[page] && !pageConfig[page].has(page)) {
        htFillTopIdx(pageConfig[page], data, page);
        return;
    }

    if (!data.index) {
        return;
    }

    var URL = htLoadPageMountURL(data.index, data.index, "");
    var unixEpoch = Date.now();
    var indexName = data.index;
    $.ajax({
        type: 'GET',
        url: URL,
        contentType: 'application/json; charset=utf-8',
        data: 'nocache='+unixEpoch,
        async: true,
        dataType: 'json',
        success: function(d) {
            if (d.length == 0) {
                htRemovePendingIndex(indexName);
                htWriteNavigation();
                return false;
            }

            if (htIsIndexLoaded(indexName) == false) {
                htLoadIndex(d, arg, indexName);
            }

            // This index has now been received and processed; stop tracking it
            // so the navigation retry loop terminates.
            htRemovePendingIndex(indexName);

            // A late index arrival must re-trigger the navigation write so a
            // previously written table is completed with all expected indexes.
            htWriteNavigation();

            return false;
        },
        error: function() {
            htRemovePendingIndex(indexName);
            htWriteNavigation();
        },
    });
}

//
//    Family Section
//

function htHandleSpecialItem(item) {
    const specialCases = {
        'date_time': true,
        'fill_dates': true
    };

    if (item.id && specialCases[item.id] &&
        item.text && item.text.constructor === vectorConstructor) {
        htFillHTDate(item.text);
    }
}

function htFillFamilyList(table, target) {
    if (!Array.isArray(table)) { return; }

    const siteLanguage = $('#site_language').val();
    const siteCalendar = $('#site_calendar').val();

    for (const i in table) {
        const item = table[i];
        if (item.target == undefined) {
            htHandleSpecialItem(item);
            continue;
        }

        $("#"+item.target).append("<div id=\"bottom"+item.id+"\" class=\"family-bottom-index\" style=\"background-color:#d6eaf8;border:1px solid #a9cce3;border-radius:8px;padding:12px 16px;margin:15px 0;box-sizing:border-box;max-width:100%;\"><h3 style=\"margin:0 0 8px 0;color:#1a3a5c;border-bottom:1px solid #a9cce3;padding-bottom:6px;\">"+item.id+"</h3></div>");
        if (item.value.constructor === vectorConstructor) {
            var rows = item.value;
            $("#bottom"+item.id).append("<ul id=\"bottomList"+item.id+"\" style=\"margin:8px 0 0 0;padding-left:20px;list-style-type:disc;background-color:transparent;\"></ul>");
            for (const k in rows) {
                htAppendLinkedListItem("#bottomList"+item.id, rows[k].id, "?page=tree&arg="+htSafeParam(rows[k].id)+"&lang="+htSafeParam(siteLanguage)+"&cal="+htSafeParam(siteCalendar), rows[k].value, undefined, "tree", rows[k].id, "margin:4px 0;");
            }
        }
        // Ensure inline style persists even if CSS is overridden; also apply via jQuery css for dynamic content
        $("#bottom"+item.id).css({"background-color":"#d6eaf8","border":"1px solid #a9cce3","border-radius":"8px","padding":"12px 16px","margin":"15px 0"});
    }
}

//
//    Exercise Section
//

function htCheckExerciseAnswer(val0, val1, answer, explanation) {
    const ans = parseInt($("input[name="+val0+"]:checked").val());
    var text = "";
    var format = "";
    if (ans == val1) {
        text = keywords[27];
        format = "green";
    } else {
        text = keywords[28];
        format = "red";
    }

    if ($(answer).length > 0) {
        $(answer).text(text).css("color", format);
    }

    if ($(explanation).length > 0) {
        $(explanation).css("color", format).css("display","block").css("visibility","visible");
    }

    return false;
}

// Renders the yes/no exercise questions and their answer key.
function htWriteQuestions(table, later, idx)
{
    const localLang = $("#site_language").val();
    const localCalendar = $("#site_calendar").val();
    var questions = "<p><h3>"+keywords[50]+"</h3><ol>";
    var tmpAnswers = "<p class=\"ht_description\"><span id=\"htAnswersToBeUsed\">";
    var total = 0;
    for (const i in table) {
        let item = table[i];
        var question = htApplySourceLinks(item.question, item.source, localLang, localCalendar);
        var additionalInfo = item.additionalInfo;
        if (additionalInfo && additionalInfo.indexOf("<htcite") >= 0) {
            additionalInfo = htApplySourceLinks(additionalInfo, item.source, localLang, localCalendar);
        }
        questions += "<li>"+question+" <input type=\"radio\" id=\"ans"+i+"yes\" name=\"exercise"+i+"\" value=\"1\" /> <b><label>"+keywords[31]+"</label></b> <input type=\"radio\" id=\"ans"+i+"no\" name=\"exercise"+i+"\" value=\"0\" /> <b><label>"+keywords[32]+"</label></b>. <span class=\"ht_description\" id=\"explanation"+i+"\"><span id=\"answer"+i+"\"></span> "+additionalInfo+"</span></li>";
        tmpAnswers += (item.yesNoAnswer == "Yes") ? 1+";" : 0+";";
        total++;
    }
    questions += "</ol><input id=\"btncheck\" type=\"button\" onclick=\"return false;\" value=\""+keywords[29]+"\" /> <input id=\"btnnew\" type=\"button\" onclick=\"return false;\" value=\""+keywords[30]+"\" /></p>";
    tmpAnswers += "</span><span id=\"htTotalQuestions\">"+total+"</span></p>";

    htAddPaperDivs("#paper", "exercises0", questions, "", later, idx);
    htAddPaperDivs("#paper", "exercises1", tmpAnswers, "", later, idx+1000);
}

function htLoadAnswersFromExercise()
{
    var ret = [];
    const end = parseInt($("#htTotalQuestions").html());

    if (!end) {
        return end;
    }

    var htmlValues = $("#htAnswersToBeUsed").html();
    if (htmlValues == undefined) {
        return end;
    }

    var values = htmlValues.split(";");
    for (let i = 0; i < end; i++) {
        ret.push(parseInt(values[i]));
    }

    $("#htAnswersToBeUsed").html("");
    return ret;
}

//
//    Game Section
//

function htWriteGame(table, later, idx)
{
    const localLang = $("#site_language").val();
    const localCalendar = $("#site_calendar").val();
    htGameImageList = [];
    var total = 0;
    for (const i in table) {
        let item = table[i];
        var finalText = item.imageDesc;
        if (item.date_time) {
            var localDate = item.date_time;
            for (const j in localDate) {
                finalText = finalText.replace("<htdate"+j+">", htMountSpecificDate(localDate[j], localLang, localCalendar));
            }
        }
        htGameImageList.push( { "imageDesc" : finalText, "imagePath": item.imagePath });
        total++;
    }

    var finalData = "<span id=\"htTotalGameData\" style=\"visibility: hidden;\">"+total+"</span></p>";
    htAddPaperDivs("#paper", "game1", finalData, "", later, idx+1000);
}

function htLoadGameData()
{
    return htGameImageList;
}

//
//    Games Section
//

// Copied from https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Math/random [2024-01-13]
function htGetRandomArbitrary(min, max) {
    min = Math.ceil(min);
    max = Math.floor(max);
    return Math.floor(Math.random() * (max - min) + min);
}

function htInsertNumberField(id, min, max)
{
    return "<div class=\"number-input\" id=\""+id+"\"><i class=\"fa-solid fa-caret-down downArrowWithFA\" name=\"numberDown"+id+"\"></i><input id=\"numberField"+id+"\" type=\"number\" min=\""+min+"\" max=\""+max+"\" readonly /><i class=\"fa-solid fa-caret-up upArrowWithFA\" name=\"numberUp"+id+"\"></i></div>";
}

function htShowSlideDivs(x, index) {
    if (x == undefined || x.length === 0) {
        return;
    }
    if (index < 0 || index >= x.length) {
        return;
    }

    for (let i = 0; i < x.length; i++) {
        x[i].style.display = "none";
    }
    x[index].style.display = "block";
}

function htShowSlideDivsAuto(x, index, stopMax) {
    if (x == undefined || x.length === 0) {
        return;
    }
    if (index < 0 || index >= x.length) {
        index = 0;
    }

    for (let i = 0; i < x.length; i++) {
        x[i].style.display = "none";
    }
    x[index].style.display = "block";

    ++index;
    if (stopMax == true && index == x.length) {
        return 0;
    }

    if (index == x.length) {
        index = 0;
    } else if (index < 0) {
        index = x.length - 1;
    }

    return setTimeout(() => { smGameTimeoutID = htShowSlideDivsAuto(x, index, stopMax) }, 6000);
}

function htAddAlterQImages(id)
{
    var htImgSrcPrefix = htGetImgSrcPrefix();
    var kingOrder = [ "<i>Popol Hol</i> (2), <i>Yax K'uk' Mo'</i> (1),<br /> <i>Yax Pasaj Chan Yopaat</i> (16), <i>K'ahk' Yipyaj Chan K'awiil</i> (15)", "? (6), ? (5),<br /> <i>K'altuun Hix</i> (4), ? (3)", "<i>Moon Jaguar</i> (10), ? (9),<br /> <i>Wi' Yohl K'inich</i> (8), <i>Bahlam Nehn</i> (7)", "- <i>K'ahk' Joplaj Chan K'awiil</i> (14), <i>Waxaklajuun Ubaah K'awiil</i> (13),<br /> <i>K'ahk' Uti' Witz K'awiil</i> (12), <i>Butz' Chan</i> (11)"  ];
    $(id).html("");
    for (let i = 0; i < 4; i++) {
        $(id).append("<div class=\"htSlide\"> <div class=\"htSlideCounter\">"+(i + 1)+" / 4</div> <img class=\"imgGameSize\" src=\""+htImgSrcPrefix+"images/Copan/CopanAltarGenealogy"+i+".jpg\" id=\"imgCopan"+i+"\" onclick=\"htImageZoom('imgCopan"+i+"', '0%')\"><div class=\"htSlideCaption\">"+kingOrder[i]+"</div></div>");
    }
    $(id).append("<i class=\"fa-solid fa-chevron-left htSlidePrev\" onclick=\"htPlusDivs(-1);\"></i> <i class=\"fa-solid fa-chevron-right htSlideNext\" onclick=\"htPlusDivs(1);\"></i>");
}

function htToggleSidebar() {
    var sidebar = document.querySelector('.side-bar');
    var isActive = false;
    if (sidebar) {
        sidebar.classList.toggle('active');
        isActive = sidebar.classList.contains('active');
    }
    try {
        var hamburger = document.getElementById('hamburgerMenu');
        if (hamburger && hamburger.setAttribute) {
            hamburger.setAttribute('aria-expanded', isActive ? 'true' : 'false');
        }
    } catch (e) {
    }
}

// Step 2: keep the yellow top banner exactly as tall as the fixed
// hamburger menu, and keep .ht-layout padded below the fixed banner so
// page text never slides behind the title or menu. Called on
// load/resize so zoom and font scaling stay in sync; CSS values are
// the fallback.
function htSyncTopBanner() {
    try {
        var hamburger = document.getElementById('hamburgerMenu');
        var banner = document.getElementById('htTopBanner');
        if (!hamburger || !banner || !banner.style) {
            return 0;
        }
        var h = hamburger.offsetHeight || 0;
        if (h > 0) {
            banner.style.minHeight = h + 'px';
        }
        var layout = document.getElementById('htLayout');
        var bannerH = banner.offsetHeight || h || 0;
        if (layout && layout.style && bannerH > 0) {
            layout.style.paddingTop = (bannerH + 14) + 'px';
        }
        return bannerH;
    } catch (e) {
    }
    return 0;
}

// Step 1: 5% side gutters only on large regions. Mirror the CSS
// (max-width: 800px), (max-height: 600px) rule in JS so resize/zoom
// keeps body/html .ht-narrow in sync and small regions use full width.
function htUpdateLayoutGutter() {
    var w = 1024;
    var h = 768;
    try {
        if (typeof window !== 'undefined') {
            if (typeof window.innerWidth === 'number') {
                w = window.innerWidth;
            }
            if (typeof window.innerHeight === 'number') {
                h = window.innerHeight;
            }
        }
    } catch (e) {
    }
    var narrow = (w < 800 || h < 600);
    try {
        if (typeof document !== 'undefined') {
            if (document.body && document.body.classList) {
                if (narrow) {
                    document.body.classList.add('ht-narrow');
                } else {
                    document.body.classList.remove('ht-narrow');
                }
            }
            if (document.documentElement && document.documentElement.classList) {
                if (narrow) {
                    document.documentElement.classList.add('ht-narrow');
                } else {
                    document.documentElement.classList.remove('ht-narrow');
                }
            }
        }
    } catch (e) {
    }
    return narrow;
}

if (typeof window !== 'undefined' && window.addEventListener) {
    window.addEventListener('resize', function() {
        htUpdateLayoutGutter();
        htSyncTopBanner();
    });
    window.addEventListener('load', htSyncTopBanner);
    window.addEventListener('load', htFitCalendarSelect);
    window.addEventListener('load', htSyncLanguageButton);
    window.addEventListener('load', htSyncBreakButton);
    window.addEventListener('load', htSyncFontButton);
}

// Tooltip texts for the top-bar icon buttons, stored in
// lang/<lang>/common_keywords.json (keywords[39], keywords[141] and
// keywords[40]) so they are translated with the rest of the UI.
// Those slots previously held the "Language", "Break" and "Date format"
// labels, which were only written to the nonexistent #index_lang,
// #index_recreio elements (keywords[40] had no readers at all).
// Fallbacks are English.
var htLangTipIdx = 39;
var htBreakTipIdx = 141;
var htCalTipIdx = 40;

function htTopButtonTip(idx, fallback) {
    try {
        if (typeof keywords !== 'undefined' && keywords && keywords[idx]) {
            return keywords[idx];
        }
    } catch (eTip) {
    }
    return fallback;
}

function htRefreshTopButtonTooltips() {
    htFitCalendarSelect();
    htSyncLanguageButton();
    htSyncBreakButton();
    htSyncFontButton();
}

// Calendar icon button: the visible control is a calendar symbol
// (#site_calendar_btn) overlaying the native select (#site_calendar).
// The select stays functional but invisible, so clicking the icon
// opens the native popup with the current calendar selected. The select
// overlays the button and captures all mouse events, so the tooltip
// (tip + selected option text) is set on the select itself, with a copy
// on the button; called on init, on change and after calendar option
// texts update.
// Kept under the historic htFitCalendarSelect name for callers
// (js/index.js, minified bundles).
function htFitCalendarSelect() {
    try {
        if (typeof document === 'undefined' || !document.getElementById) {
            return 0;
        }
        var sel = document.getElementById('site_calendar');
        if (!sel || !sel.options || sel.selectedIndex < 0) {
            return 0;
        }
        var opt = sel.options[sel.selectedIndex];
        var text = (opt && opt.text) || '';
        if (!text) {
            return 0;
        }
        var tip = htTopButtonTip(htCalTipIdx, 'Calendar used to display dates');
        var label = tip + ': ' + text;
        var btn = document.getElementById('site_calendar_btn');
        if (btn) {
            if (btn.setAttribute) {
                btn.setAttribute('title', label);
                btn.setAttribute('aria-label', label);
            } else {
                btn.title = label;
            }
        }
        // The invisible select overlays the button and captures every mouse
        // event, so the hover tooltip must live on the select itself; the
        // button keeps a copy in case the overlay layout ever changes.
        try {
            if (sel.setAttribute) {
                sel.setAttribute('title', label);
            } else {
                sel.title = label;
            }
        } catch (eSelTip) {
        }
        // Drop any stale fitted width from the old text-sized select.
        try {
            if (sel.style) {
                sel.style.width = '';
            }
        } catch (eWidth) {
        }
        return text.length;
    } catch (e) {
    }
    return 0;
}

// Language icon button: the visible control is a language symbol
// (#site_language_btn) overlaying the native select (#site_language).
// The select stays functional but invisible, so clicking the icon
// opens the native popup with the current language selected. The tooltip
// (tip + selected option text) is set on the overlaying select, with a
// copy on the button; called on init, on change and after language
// option texts update.
function htSyncLanguageButton() {
    try {
        if (typeof document === 'undefined' || !document.getElementById) {
            return 0;
        }
        var sel = document.getElementById('site_language');
        if (!sel || !sel.options || sel.selectedIndex < 0) {
            return 0;
        }
        var opt = sel.options[sel.selectedIndex];
        var text = (opt && opt.text) || '';
        if (!text) {
            return 0;
        }
        var btn = document.getElementById('site_language_btn');
        if (btn) {
            if (btn.setAttribute) {
                var langTip = htTopButtonTip(htLangTipIdx, 'Select the language to display the content');
                var langLabel = langTip + ': ' + text;
                btn.setAttribute('title', langLabel);
                btn.setAttribute('aria-label', langLabel);
                // See htFitCalendarSelect: the overlaying select is the real
                // hover target, so it carries the tooltip as well.
                try {
                    if (sel.setAttribute) {
                        sel.setAttribute('title', langLabel);
                    } else {
                        sel.title = langLabel;
                    }
                } catch (eSelTip) {
                }
            } else {
                btn.title = text;
            }
        }
        // Drop any stale width from the old inline listbox layout.
        try {
            if (sel.style) {
                sel.style.width = '';
            }
        } catch (eWidth) {
        }
        return text.length;
    } catch (e) {
    }
    return 0;
}

// Break icon button: the visible control is a clock symbol
// (#site_recreio_btn) overlaying the native select (#site_recreio).
// The select stays functional but invisible, so clicking the icon
// opens the native popup with the current break length selected.
// The tooltip (tip + selected option text) is set on the overlaying
// select, with a copy on the button; called on init and on change.
function htSyncBreakButton() {
    try {
        if (typeof document === 'undefined' || !document.getElementById) {
            return 0;
        }
        var sel = document.getElementById('site_recreio');
        if (!sel || !sel.options || sel.selectedIndex < 0) {
            return 0;
        }
        var opt = sel.options[sel.selectedIndex];
        var text = (opt && opt.text) || '';
        if (!text) {
            return 0;
        }
        var btn = document.getElementById('site_recreio_btn');
        if (btn) {
            if (btn.setAttribute) {
                var breakTip = htTopButtonTip(htBreakTipIdx, 'Set the break interval and remember to drink some water');
                var breakLabel = breakTip + ': ' + text;
                btn.setAttribute('title', breakLabel);
                btn.setAttribute('aria-label', breakLabel);
                // See htFitCalendarSelect: the overlaying select is the real
                // hover target, so it carries the tooltip as well.
                try {
                    if (sel.setAttribute) {
                        sel.setAttribute('title', breakLabel);
                    } else {
                        sel.title = breakLabel;
                    }
                } catch (eSelTip) {
                }
            } else {
                btn.title = text;
            }
        }
        // Drop any stale width from the old inline select layout.
        try {
            if (sel.style) {
                sel.style.width = '';
            }
        } catch (eWidth) {
        }
        return text.length;
    } catch (e) {
    }
    return 0;
}

// Top-bar preference persistence: language, calendar, break interval and
// letter size are kept in localStorage. The first visit stores the current
// selections; any user change updates them; every later visit restores the
// latest configuration before the page content loads. Explicit URL query
// parameters (?lang=, ?cal=, ?rec=, ?font=) keep precedence over the stored
// values because they represent a deliberate shared link.
var htPrefsKeys = {
    lang: 'ht_lang',
    calendar: 'ht_calendar',
    recreio: 'ht_recreio',
    font: 'ht_font_size',
    treeSexColors: 'ht_tree_sex_colors',
    treeDates: 'ht_tree_dates',
    treeOrder: 'ht_tree_order'
};

function htPrefsRead(key) {
    try {
        if (typeof localStorage !== 'undefined' && localStorage.getItem) {
            var v = localStorage.getItem(key);
            if (typeof v === 'string' && v.length > 0 && v.length <= 64) {
                return v;
            }
        }
    } catch (e) {
    }
    return '';
}

function htPrefsWrite(key, value) {
    try {
        if (typeof localStorage !== 'undefined' && localStorage.setItem) {
            if (typeof value === 'string' && value.length > 0 && value.length <= 64) {
                localStorage.setItem(key, value);
                return true;
            }
        }
    } catch (e) {
    }
    return false;
}

// Reports whether the given select currently offers the value as an option,
// so only real choices are ever restored from storage.
function htSelectHasValue(id, value) {
    try {
        if (!value) {
            return false;
        }
        if (typeof document !== 'undefined' && document.querySelector) {
            return !!document.querySelector('#' + id + ' option[value="' + value + '"]');
        }
    } catch (e) {
    }
    return false;
}

function htGetStoredLang() {
    var v = htPrefsRead(htPrefsKeys.lang);
    return htSelectHasValue('site_language', v) ? v : '';
}

function htGetStoredCalendar() {
    var v = htPrefsRead(htPrefsKeys.calendar);
    return htSelectHasValue('site_calendar', v) ? v : '';
}

function htGetStoredRecreio() {
    var v = htPrefsRead(htPrefsKeys.recreio);
    return htSelectHasValue('site_recreio', v) ? v : '';
}

// Detects the calendar used by the environment (browser locale) and maps it
// to one of the site calendar values. Returns '' only when no calendar
// could be identified at all; callers fall back to 'gregory' instead.
function htDetectLocalCalendar() {
    try {
        var cal = '';
        if (typeof Intl !== 'undefined' && Intl.DateTimeFormat) {
            var fmt = new Intl.DateTimeFormat();
            if (fmt && typeof fmt.resolvedOptions === 'function') {
                var ro = fmt.resolvedOptions();
                if (ro && typeof ro.calendar === 'string') {
                    cal = ro.calendar.toLowerCase();
                }
            }
        }
        if (!cal) {
            return '';
        }
        // Intl names several Islamic variants; the site offers a single one.
        if (cal.indexOf('islamic') === 0) {
            return 'islamic';
        }
        switch (cal) {
            case 'gregory':
            case 'iso8601':
                return 'gregory';
            case 'hebrew':
                return 'hebrew';
            case 'persian':
                return 'persian';
            case 'chinese':
                return 'chinese';
            case 'japanese':
                return 'japanese';
            case 'indian':
                return 'shaka';
            default:
                return '';
        }
    } catch (e) {
    }
    return '';
}

// Fallback resolvers for stale or missing stored values. They never return
// an empty value: the language resolver identifies the environment idiom
// ('en-' maps to 'en-US', 'es-' to 'es-ES', 'pt-' to 'pt-BR') and defaults
// to 'en-US' when none of the three is found; the calendar resolver maps
// the environment calendar (Gregorian, Muslim and the other supported
// calendars) and defaults to 'gregory' when nothing is found. Whether the
// resolved value is actually offered is still verified before any selection
// (see htApplySelectValue).
function htResolveLangFallback() {
    try {
        var lang = '';
        if (typeof navigator !== 'undefined' && navigator) {
            lang = navigator.language || navigator.userLanguage || '';
        }
        if (typeof lang === 'string' && lang.length >= 2) {
            var prefix = lang.substring(0, 2).toLowerCase();
            if (prefix === 'es') {
                return 'es-ES';
            }
            if (prefix === 'pt') {
                return 'pt-BR';
            }
            if (prefix === 'en') {
                return 'en-US';
            }
        }
    } catch (e) {
    }
    return 'en-US';
}

function htResolveCalendarFallback() {
    try {
        var d = htDetectLocalCalendar();
        if (d) {
            return d;
        }
    } catch (e) {
    }
    return 'gregory';
}

// Assigns value to the select only when value is offered as an option.
// When value is missing or its option no longer exists (for example a
// language made unavailable), the environment-aware fallback is used
// instead of leaving the control blank; only when there is neither a
// usable value nor a usable fallback is the control left untouched.
// Returns the value effectively selected, or '' when the select is missing
// or the assignment did not take effect.
function htApplySelectValue(id, value, fallback) {
    try {
        if (typeof document === 'undefined' || !document.getElementById) {
            return '';
        }
        var sel = document.getElementById(id);
        if (!sel) {
            return '';
        }
        var chosen = '';
        if (value && htSelectHasValue(id, value)) {
            chosen = value;
        } else if (fallback && htSelectHasValue(id, fallback)) {
            chosen = fallback;
        }
        if (chosen) {
            try {
                sel.value = chosen;
            } catch (eVal) {
                return '';
            }
        }
        var actual = '';
        try {
            actual = sel.value || '';
        } catch (eRead) {
        }
        if (chosen && actual !== chosen) {
            return '';
        }
        return actual;
    } catch (e) {
    }
    return '';
}

// Applies the latest stored configuration to the top-bar selects. Selects
// without a valid stored value are left untouched, keeping their HTML
// defaults until the page initializer resolves them.
function htRestoreStoredPrefs() {
    try {
        if (typeof document === 'undefined' || !document.getElementById) {
            return false;
        }
        var lang = htApplySelectValue('site_language', htPrefsRead(htPrefsKeys.lang), htResolveLangFallback());
        var cal = htApplySelectValue('site_calendar', htPrefsRead(htPrefsKeys.calendar), htResolveCalendarFallback());
        var rec = htApplySelectValue('site_recreio', htPrefsRead(htPrefsKeys.recreio), '30');
        var font = htApplySelectValue('site_font_size', htPrefsRead(htPrefsKeys.font), 'default');
        htApplyFontSize(font || 'default');
        return !!(lang || cal || rec || font);
    } catch (e) {
    }
    return false;
}

// Stores the current top-bar selections, so the first visit records them
// and later programmatic resolutions (URL parameters, defaults) persist.
// Only values still offered as options are stored, so a selection left
// blank by a removed option can never overwrite the stored configuration.
function htStoreTopPrefs() {
    try {
        if (typeof document === 'undefined' || !document.getElementById) {
            return false;
        }
        var ids = ['site_language', 'site_calendar', 'site_recreio', 'site_font_size'];
        var keys = [htPrefsKeys.lang, htPrefsKeys.calendar, htPrefsKeys.recreio, htPrefsKeys.font];
        for (var i = 0; i < ids.length; i++) {
            var sel = document.getElementById(ids[i]);
            if (sel && sel.value && htSelectHasValue(ids[i], sel.value)) {
                htPrefsWrite(keys[i], sel.value);
            }
        }
        return true;
    } catch (e) {
    }
    return false;
}

// Letter-size control: the visible control is a text-height symbol
// (#site_font_size_btn) overlaying the native select (#site_font_size).
// Three options: small, default (current font) and large. Default keeps
// no class on <html> so the media queries keep controlling the size;
// small/large add ht-font-small/ht-font-large, which win by specificity.
// The choice persists in localStorage under ht_font_size.
// Tooltip has an English fallback; option texts are language-neutral.
function htGetStoredFontSize() {
    try {
        if (typeof localStorage !== 'undefined' && localStorage.getItem) {
            var stored = localStorage.getItem('ht_font_size');
            if (stored === 'small' || stored === 'large' || stored === 'default') {
                return stored;
            }
        }
    } catch (e) {
    }
    return 'default';
}

function htApplyFontSize(size) {
    try {
        if (size !== 'small' && size !== 'large' && size !== 'default') {
            size = 'default';
        }
        var htmlEl = null;
        try {
            if (typeof document !== 'undefined' && document.documentElement) {
                htmlEl = document.documentElement;
            }
        } catch (eHtml) {
        }
        if (htmlEl && htmlEl.classList) {
            try {
                htmlEl.classList.remove('ht-font-small');
                htmlEl.classList.remove('ht-font-large');
                if (size === 'small') {
                    htmlEl.classList.add('ht-font-small');
                } else if (size === 'large') {
                    htmlEl.classList.add('ht-font-large');
                }
            } catch (eClass) {
            }
        }
        try {
            if (typeof localStorage !== 'undefined' && localStorage.setItem) {
                localStorage.setItem('ht_font_size', size);
            }
        } catch (eStore) {
        }
        try {
            if (typeof htSyncTopBanner === 'function') {
                htSyncTopBanner();
            }
        } catch (eBanner) {
        }
    } catch (e) {
    }
    return size;
}

function htSyncFontButton() {
    try {
        if (typeof document === 'undefined' || !document.getElementById) {
            return 0;
        }
        var stored = htGetStoredFontSize();
        var sel = document.getElementById('site_font_size');
        if (!sel) {
            htApplyFontSize(stored);
            return 0;
        }
        var chosen = stored;
        try {
            var current = sel.value;
            if (current === 'small' || current === 'large' || current === 'default') {
                chosen = current;
            } else if (sel.value !== stored) {
                sel.value = stored;
            }
        } catch (eVal) {
        }
        htApplyFontSize(chosen);
        if (!sel.options || sel.selectedIndex < 0) {
            return 0;
        }
        var opt = sel.options[sel.selectedIndex];
        var text = (opt && opt.text) || chosen;
        if (!text) {
            return 0;
        }
        var label = 'Letter size: ' + text;
        var btn = document.getElementById('site_font_size_btn');
        if (btn) {
            if (btn.setAttribute) {
                btn.setAttribute('title', label);
                btn.setAttribute('aria-label', label);
            } else {
                btn.title = label;
            }
        }
        // See htFitCalendarSelect: the overlaying select is the real hover
        // target, so it carries the tooltip as well.
        try {
            if (sel.setAttribute) {
                sel.setAttribute('title', label);
            } else {
                sel.title = label;
            }
        } catch (eSelTip) {
        }
        try {
            if (sel.style) {
                sel.style.width = '';
            }
        } catch (eWidth) {
        }
        return text.length;
    } catch (e) {
    }
    return 0;
}

// Opens the native select that sits behind a top-bar icon button. The
// button is the only tab stop (each select carries tabindex="-1"), so
// keyboard activation focuses the select and, where the browser supports
// it, opens its popup; the arrow keys then change the value as usual.
function htOpenNativeSelect(id) {
    try {
        var sel = document.getElementById(id);
        if (!sel) {
            return false;
        }
        sel.focus();
        if (typeof sel.showPicker === 'function') {
            try {
                sel.showPicker();
            } catch (ePicker) {
            }
        }
    } catch (e) {
    }
    return false;
}

if (typeof document !== 'undefined' && document.addEventListener) {
    document.addEventListener('DOMContentLoaded', function() {
        htRestoreStoredPrefs();
        htUpdateLayoutGutter();
        htSyncTopBanner();
        htFitCalendarSelect();
        htSyncLanguageButton();
        htSyncBreakButton();
        htSyncFontButton();
    });
    document.addEventListener('change', function(e) {
        if (e && e.target && e.target.id === 'site_calendar') {
            htPrefsWrite(htPrefsKeys.calendar, e.target.value);
            htFitCalendarSelect();
            htRefreshCalendarFigures();
        }
        if (e && e.target && e.target.id === 'site_language') {
            htPrefsWrite(htPrefsKeys.lang, e.target.value);
            htSyncLanguageButton();
            htRefreshCalendarFigures();
        }
        if (e && e.target && e.target.id === 'site_recreio') {
            htPrefsWrite(htPrefsKeys.recreio, e.target.value);
            htSyncBreakButton();
        }
        if (e && e.target && e.target.id === 'site_font_size') {
            htApplyFontSize(e.target.value);
            htSyncFontButton();
        }
    });
    try {
        if (document.readyState && document.readyState !== 'loading') {
            htUpdateLayoutGutter();
            htSyncTopBanner();
        }
    } catch (e) {
    }
}

// Move the abacus decimal point to the column under a click/touch on the
// horizontal decimal track. This works for both the shared board and the
// legacy abacuses that keep their own drawing code.
function htHandleAbacusTrackClick(e) {
    if (typeof localSorobanController === 'undefined' || !localSorobanController) return;
    const canvas = e && e.target;
    if (!canvas || canvas.id !== 'sorobanCanvas') return;
    if (localSorobanController.abacusMode === 'schyoty') return;
    if (localSorobanController.trackClickAllowed === false) return;
    if (!e.touches && e.button !== 0) return;

    const rect = canvas.getBoundingClientRect();
    if (!rect.width || !rect.height) return;
    let clientX, clientY;
    if (e.touches) {
        if (!e.touches.length) return;
        clientX = e.touches[0].clientX;
        clientY = e.touches[0].clientY;
    } else {
        clientX = e.clientX;
        clientY = e.clientY;
    }
    const x = (clientX - rect.left) * (canvas.width / rect.width);
    const y = (clientY - rect.top) * (canvas.height / rect.height);

    if (y < localSorobanController.decimalTrackTop || y > localSorobanController.decimalTrackBottom) return;

    const markerX = localSorobanController.startX + localSorobanController.decimalMarkerCol * localSorobanController.colWidth;
    if (Math.hypot(x - markerX, y - localSorobanController.decimalTrackY) < localSorobanController.ballRadius + 10) return;

    const col = Math.round((x - localSorobanController.startX) / localSorobanController.colWidth);
    if (col < 0 || col >= localSorobanController.COLUMNS) return;
    const columnX = localSorobanController.startX + col * localSorobanController.colWidth;
    if (Math.abs(x - columnX) > localSorobanController.colWidth / 2) return;

    if (typeof htSorobanMoveDecimalMarkerToColumn === 'function') {
        htSorobanMoveDecimalMarkerToColumn(col);
    } else {
        localSorobanController.decimalMarkerCol = col;
        if (typeof htSorobanRender === 'function') htSorobanRender();
        if (typeof htSorobanUpdateDisplay === 'function') htSorobanUpdateDisplay();
    }
}

document.addEventListener('mousedown', htHandleAbacusTrackClick);
document.addEventListener('touchstart', htHandleAbacusTrackClick, { passive: true });

document.addEventListener('click', function(e) {
    var sidebar = document.querySelector('.side-bar');
    var hamburger = document.getElementById('hamburgerMenu');
    if (sidebar && sidebar.classList.contains('active')) {
        if (!sidebar.contains(e.target) && (!hamburger || !hamburger.contains(e.target))) {
            sidebar.classList.remove('active');
        }
    }
});

$(document).on('click', '.menu a', function() {
    $('.side-bar').removeClass('active');
});

