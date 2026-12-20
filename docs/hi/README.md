# Magic V2Ray

[English](../README.md) | [हिन्दी](./README.md) | [Tiếng Việt](../vi/README.md) | [Русский](../ru/README.md) | [简体中文](../zh-CN/README.md) | [繁體中文（台灣）](../zh-TW/README.md) | [繁體中文（香港）](../zh-HK/README.md)

<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../images/1.jpg">
    <source media="(prefers-color-scheme: light)" srcset="../images/4.jpg">
    <img alt="Magic V2Ray Dashboard" src="../images/4.jpg" width="30%">
  </picture>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../images/2.jpg">
    <source media="(prefers-color-scheme: light)" srcset="../images/5.jpg">
    <img alt="Magic V2Ray Navigation Menu" src="../images/5.jpg" width="30%">
  </picture>
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../images/3.jpg">
    <source media="(prefers-color-scheme: light)" srcset="../images/6.jpg">
    <img alt="Magic V2Ray Import Menu" src="../images/6.jpg" width="30%">
  </picture>
</div>

<div align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="../images/magic-v2ray-dark.png">
    <source media="(prefers-color-scheme: light)" srcset="../images/magic-v2ray-light.png">
    <img alt="Magic V2Ray Desktop" src="../images/magic-v2ray-light.png" width="92%">
  </picture>
</div>

Android डिवाइस के लिए एक शक्तिशाली और आधुनिक इंटरनेट प्रॉक्सी मैनेजर (**Root** और **Non-Root** दोनों मोड को सपोर्ट करता है)। यह आपके कनेक्शन को सुरक्षित रखने, नेटवर्क प्रतिबंधों को बायपास करने और अन्य डिवाइस के साथ कनेक्शन साझा करने के लिए सिस्टम और ऐप ट्रैफ़िक को हाई-परफ़ॉर्मेंस प्रॉक्सी कोर के ज़रिए रूट करता है।

---

## डाउनलोड

- **स्थिर रिलीज़ (Stable release)**: [GitHub Releases](https://github.com/vincentng295/Magic_V2Ray/releases)
- **अल्फ़ा बिल्ड (नए फ़ीचर्स की अर्ली एक्सेस)**: [alpha-build](https://github.com/vincentng295/Magic_V2Ray/tree/alpha-build)

---

## Magic V2Ray क्या है?

**Magic V2Ray** Android के लिए एक एडवांस नेटवर्क क्लाइंट है। एक स्टैंडअलोन Android ऐप के रूप में बनाया गया यह ऐप आपके डिवाइस पर बिना रुकावट नेटवर्क कनेक्शन देने के लिए मैनेजमेंट टूल्स और प्रॉक्सी कोर को नेटिव रूप से पैकेज करता है।

**v2.0** से, Magic V2Ray Android की `VpnService` पर आधारित **Non-Root Mode** पेश करता है, जिससे बिना रूट वाले यूज़र्स भी प्रॉक्सी इंजन को आसानी से चला सकते हैं। रूट यूज़र्स को पहले की तरह कर्नेल-लेवल डेमन रूटिंग, लगातार बैकग्राउंड प्रोसेसिंग और लो-लेवल पैकेट मार्किंग मिलती रहती है।

इसमें प्रॉक्सी कॉन्फ़िगरेशन व्यवस्थित करने, सब्सक्रिप्शन मैनेज करने और नेटवर्क की निगरानी करने के लिए एक साफ़-सुथरा Web UI शामिल है।

---

## मुख्य विशेषताएँ और ऑपरेशन मोड

### 1. Root Mode (Daemon Engine)
रूट किए गए डिवाइस (Magisk, KernelSU, APatch) पर अधिकतम स्थिरता और एडवांस नेटवर्क रूटिंग के लिए डिज़ाइन किया गया:
- **इमॉर्टल कनेक्शन:** रूट-लेवल सिस्टम डेमन के रूप में चलता है। भारी मेमोरी प्रेशर में भी OS Low Memory Killer (LMK) इस प्रोसेस को बंद नहीं करता।
- **गहरी रूटिंग कवरेज:** Netfilter लेयर पर ट्रैफ़िक इंटरसेप्ट करता है, जिससे उन सिस्टम UIDs के लिए भी ट्रांसपैरेंट प्रॉक्सी संभव होती है जहाँ सामान्य VPN नहीं पहुँच सकते।
- **कोई सिस्टम VPN स्लॉट उपयोग नहीं:** स्टैंडर्ड Android VPN स्लॉट लिए बिना काम करता है—स्टेटस बार में कोई स्थायी VPN कुंजी आइकन नहीं दिखता और प्रति-ऐप VPN के साथ कोई टकराव नहीं होता।
- **नेटिव हॉटस्पॉट / टेथरिंग:** `PREROUTING` पर ट्रैफ़िक इंटरसेप्ट करके टेथर्ड डिवाइस (Wi-Fi Hotspot, USB Tethering) को अपने आप प्रॉक्सी टनल से रूट करता है।
- **डायनामिक रिकनेक्ट:** तुरंत Wi-Fi ↔ Cellular स्विच के लिए सीधे कर्नेल नेटवर्क इवेंट्स (`ip monitor`) सुनता है।

### 2. Non-Root Mode (VpnService)
**v2.0** से, बिना रूट वाले डिवाइस Android के नेटिव `VpnService` इंजन के ज़रिए Magic V2Ray को आसानी से चला सकते हैं:
- सुरक्षित, स्टैंडर्ड यूज़र-स्पेस प्रॉक्सी रूटिंग।
- किसी रूट या कस्टम कर्नेल मॉड्यूल की आवश्यकता नहीं।

---

## अतिरिक्त फ़ीचर्स

- **क्विक सेटिंग्स टाइल:** सीधे नोटिफिकेशन शेड से प्रॉक्सी इंजन चालू/बंद करें। टाइल को देर तक दबाने से ऐप खुलता है।
- **लाइव मॉड्यूल अपडेट्स:** वर्ज़न 176 और उससे ऊपर के लिए लाइव अपडेट को सपोर्ट करता है—डिवाइस रीबूट किए बिना सर्विस को सीधे अपग्रेड करें।
- **कैटेगरी ऑर्गनाइज़ेशन:** अपने प्रॉक्सी सर्वरों को कस्टम फ़ोल्डर/कैटेगरी में समूहित करें।
- **स्मार्ट सब्सक्रिप्शन इम्पोर्ट:** सब्सक्रिप्शन URL, रॉ कॉन्फ़िगरेशन या मिक्स टेक्स्ट कोड आसानी से पेस्ट करें।
- **वन-क्लिक ऑटो-रीलोड:** एक टैप से अपने सब्सक्रिप्शन को अप-टू-डेट रखें।
- **बिना रूट के हॉटस्पॉट शेयरिंग:** Non-Root मोड में Shizuku की मदद से प्रॉक्सी को हॉटस्पॉट / USB क्लाइंट्स के साथ साझा करें (Android 13+)।
- **हॉटस्पॉट शेयरिंग:** IPv4/IPv6 Wi-Fi Hotspot के ज़रिए अपने प्रॉक्सी कनेक्शन को लैपटॉप, कंसोल या अन्य फ़ोन के साथ साझा करें।
- **प्रोवाइडर वेबसाइट्स:** किसी VPN प्रोवाइडर की वेबसाइट को कैटेगरी के रूप में जोड़ें, उसे बिल्ट-इन मिनी ब्राउज़र में खोलें, नोड्स इम्पोर्ट करने के लिए उसके Sync बटन पर टैप करें और होम स्क्रीन पर शॉर्टकट पिन करें। देखें [Deep Links](../API.md#deep-links-for-providers)।

---

## इंस्टॉलेशन और उपयोग

Magic V2Ray एक स्टैंडअलोन Android एप्लिकेशन (`.apk`) के रूप में वितरित किया जाता है, जो फ़्लैश करने योग्य रूट मॉड्यूल zip के रूप में भी काम करता है।

> [!IMPORTANT]
> [modules.kernelsu.org](https://modules.kernelsu.org) से डाउनलोड की गई `.zip` फ़ाइल **केवल एक इंस्टॉलर** है, APK नहीं। APK डाउनलोड करने के लिए [रिपॉज़िटरी के Releases पेज](https://github.com/vincentng295/Magic_V2Ray/releases) पर जाएँ।

### Non-Root यूज़र्स
1. `magic_v2ray-*-arm64-v8a.apk` (या `-x86_64.apk`) डाउनलोड और इंस्टॉल करें।
2. ऐप खोलें, **Non-Root (VpnService) Mode** चुनें, VPN अनुमति दें और कनेक्शन शुरू करें।

### Root यूज़र्स (Magisk / KernelSU / APatch)
**विकल्प A: Root Manager से इंस्टॉल करें (Module + App)**
1. `magic_v2ray-*.apk` का नाम बदलकर `magic_v2ray-*.zip` करें।
2. इसे Magisk / KernelSU / APatch में फ़्लैश करें (Modules → Install from storage)। यह बैकग्राउंड मॉड्यूल इंस्टॉल करता है और ऐप इंटरफ़ेस के लिए `pm install` चलाता है।
3. रीबूट करें, या सीधे ऐप खोलें।

**विकल्प B: सामान्य APK इंस्टॉलेशन**
1. `magic_v2ray-*-arm64-v8a.apk` इंस्टॉल करें और खोलें।
2. Root अनुमति दें। ऐप `/data/adb/modules/magic_v2ray` में रूट डेमन इंजन अपने आप जाँचकर सेटअप कर देता है (यूज़र सेटिंग्स `/data/adb/magic_v2ray` में सुरक्षित रहती हैं)।

*नोट: मॉड्यूल का **Action** बटन (Magisk 27+ / KernelSU / APatch) सीधे ऐप लॉन्च करता है, और अगर `app.apk` मौजूद नहीं है तो उसे अपने आप इंस्टॉल कर देता है।*

---

## API और इंटीग्रेशन

Magic V2Ray के साथ इंटीग्रेट होने वाली वेबसाइटों, VPN सेलर्स और अन्य ऐप्स (डीप लिंक्स, कनेक्ट / डिस्कनेक्ट, नोड एक्सेस, अस्थायी सेटिंग्स) के लिए सभी जानकारी [API.md](../API.md) में दस्तावेज़ की गई है:

- [Deep Links for Providers](../API.md#deep-links-for-providers)
- [Connect from other apps and websites](../API.md#connect-from-other-apps-and-websites)
  - [Info and state events (API level 1)](../API.md#info-and-state-events-api-level-1)
  - [Nodes and special connect uris (API level 2, apps only)](../API.md#nodes-and-special-connect-uris-api-level-2-apps-only)
  - [Using it from Termux (or any shell)](../API.md#using-it-from-termux-or-any-shell)
  - [Temporary settings (`overrides`)](../API.md#temporary-settings-overrides)

---

## सोर्स से बिल्ड करना

```sh
./build.sh --prepare  # पहली बार: submodules और toolchains (JDK, Go, Android SDK/NDK, Gradle) डाउनलोड करने के लिए
./build.sh            # APKs (arm64-v8a, x86_64, universal) -> dist/
                      # (प्रत्येक APK को मॉड्यूल इंस्टॉलर के रूप में .zip में रीनेम भी किया जा सकता है)
```

**आवश्यकताएँ:**

* JDK 17+
* Gradle 9.4.1+ (9.4.1 अनुशंसित)
* Android SDK (`ANDROID_HOME`, टारगेट प्लेटफ़ॉर्म `android-37.0`)
* Android NDK (नेटिव हेल्पर्स के लिए)

Web UI एसेट्स `app/src/main/assets/webroot` में स्थित हैं। ऐप एक `window.ksu`-संगत ब्रिज (`exec`, `listPackages`, `getPackagesInfo`) प्रदान करता है।

---

## आभार और श्रेय

* **[Xray-core](https://github.com/XTLS/Xray-core):** अगली पीढ़ी के प्रॉक्सी प्रोटोकॉल को संभालने वाला मुख्य इंजन।
* **[curl-android](https://github.com/vvb2060/curl-android):** प्री-बिल्ट `curl` कमांड-लाइन टूल और `libcurl` स्टैटिक लाइब्रेरी prefab।
* **[bpf2socks](https://github.com/Asterisk4Magisk/bpf2socks):** प्रायोगिक `bpf2socks` रूट इंजन के पीछे का eBPF-to-SOCKS ब्रिज।

---

## लाइसेंस

इस प्रोजेक्ट का उपयोग करके आप लाइसेंस में दिए गए नियमों और शर्तों से सहमत होते हैं। अधिक जानकारी के लिए कृपया इस रिपॉज़िटरी में [LICENSE](../../LICENSE) फ़ाइल देखें।

संक्षेप में, आप इस सॉफ़्टवेयर का उपयोग, संशोधन और वितरण करने के लिए स्वतंत्र हैं, बशर्ते आप अपने प्रोजेक्ट में वही लाइसेंस और सोर्स कोड की उपलब्धता शामिल करें। इसके अलावा, इसके सोर्स कोड का उपयोग करना या इसके फ़ीचर्स को क्लोज़्ड-सोर्स सॉफ़्टवेयर में कॉपी करना लाइसेंस शर्तों का उल्लंघन हो सकता है।
