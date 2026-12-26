<div align="center" dir="rtl">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="images/header-dark.png">
  <img alt="قطف" width="420" src="images/header-light.png">
</picture>

### نسخة من fzf تجد العربية كيفما كُتبت

<p align="center" dir="rtl">
<a href="https://github.com/bilarabiya/qatf/releases/latest"><picture><source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/bilarabiya/.github/main/badges/qatf/version-dark.svg"><img alt="الإصدار" src="https://raw.githubusercontent.com/bilarabiya/.github/main/badges/qatf/version-light.svg"></picture></a>
<a href="https://github.com/bilarabiya/qatf/actions/workflows/test.yml"><picture><source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/bilarabiya/.github/main/badges/qatf/tests-dark.svg"><img alt="الاختبارات" src="https://raw.githubusercontent.com/bilarabiya/.github/main/badges/qatf/tests-light.svg"></picture></a>
<a href="https://github.com/bilarabiya/qatf/blob/arabic/LICENSE"><picture><source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/bilarabiya/.github/main/badges/qatf/license-dark.svg"><img alt="الرخصة" src="https://raw.githubusercontent.com/bilarabiya/.github/main/badges/qatf/license-light.svg"></picture></a>
<a href="https://bilarabiya.github.io/projects/qatf/"><picture><source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/bilarabiya/.github/main/badges/qatf/page-dark.svg"><img alt="الشرح في الموقع" src="https://raw.githubusercontent.com/bilarabiya/.github/main/badges/qatf/page-light.svg"></picture></a>
</p>

</div>

<div dir="rtl">

اكتب `احمد 2004` فتجد «تقرير أَحْمَد ٢٠٠٤». قطف (`qatf`) نسخة معدّلة من [fzf](https://github.com/junegunn/fzf)، المنتقي السريع للطرفية من Junegunn Choi. وكل ما تعرفه من المفاتيح والخيارات باقٍ كما هو.

</div>

<p align="center"><img alt="fzf لا تجد احمد 2004، ثم يجده قطفٌ" src="images/demo.gif"></p>

<div dir="rtl">

## ما الذي تغير

1. لا فرق بين أ إ آ ا، ولا بين ة ه، ولا ى ي، ولا ؤ و، ولا ك الفارسية والعربية.
2. الأرقام ٢٠٠٤ و 2004 سواء.
3. التشكيل والتطويل لا يمنعان الكلمة من الظهور.
4. ما تختاره يخرج كما كُتب، دون أي تغيير.

والبحث بالحروف اللاتينية كما كان. ويعيد الخيار <code dir="ltr">--literal</code> التفريق بين الحروف.

## التثبيت

أسهل طريق هو [ضبط](https://github.com/bilarabiya/dabt). يضيف الأمر `qatf` بجانب fzf التي عندك:

</div>

```sh
dabt add fzf
```

<div dir="rtl">

النسخة الجاهزة في [صفحة الإصدارات](https://github.com/bilarabiya/qatf/releases)، لأجهزة إنتل و AMD ذات 64 بت، وتعمل على أي توزيعة لينكس. ويبنيها الملف `release/build.sh`.

ولبنائها بنفسك تحتاج إلى Go:

</div>

```sh
git clone https://github.com/bilarabiya/qatf
cd qatf
go build -o qatf
```

<div dir="rtl">

اختصارات الصدفة مثل `Ctrl+R` تشغل البرنامج المسمى `fzf`. فإن أردت أن تستعمل هذه النسخة فيها فضع لها رابطا بهذا الاسم في مجلد يسبق غيره في `PATH`:

</div>

```sh
ln -s ~/.local/bin/qatf ~/.local/bin/fzf
```

<div dir="rtl">

## حدود معروفة

1. تعرض fzf النص كما تعرضه طرفيتك. إن كانت الحروف مقطّعة فجرّب [st-arabic](https://github.com/bilarabiya/st-arabic).
2. لا تبحث بالجذر أو الجمع، فلا يجد `كتاب` كلمة «كتب».

## للمطورين

شفرة العربية في `src/algo/arabic.go`، واختباراتها بجانبها. وتعليمات fzf الأصلية في [README-fzf.md](README-fzf.md). وقواعد الحروف من [يُسر](https://github.com/bilarabiya/yusr).

</div>

<br>

<div align="center" dir="rtl">

جزء من [بالعربية](https://github.com/bilarabiya) · رخصة MIT

</div>
