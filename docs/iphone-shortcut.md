# iPhone shortcut

**English** · [Italiano](comando-rapido.md)

Add an expense in a few taps: choose the category, write amount and note, done. The shortcut sends it to the
expenses chat through your bot, and FinanceTracker imports it with **Export from Telegram**.

The shortcut is the same for everyone and contains nothing personal: bot token, chat and categories are in the
`FinanceTracker.json` file of your iCloud Drive.

> **The QR code is disabled.** Scanned with the camera, the iPhone offered to search its text in the browser, bot
> token included. For now create the `FinanceTracker.json` file by hand (format at the bottom of this page) in
> *iCloud Drive → Shortcuts*.

## 1. Prepare the bot (once)

1. In Telegram open **@BotFather**, write `/newbot` and choose a name and a username (it must end with `bot`).
2. BotFather answers with the **token** (like `123456789:AAH…`). Copy it.
3. In FinanceTracker open **Settings → Telegram**. Telegram must already be connected.
4. At the bottom, in the **iPhone shortcut** section, paste the token and press **Connect the bot**.
   The app creates the channel "FinanceTracker expenses", adds the bot and chooses it as the expenses chat.
   The bot writes a test message in the channel.
5. The **QR code** appears: keep it open for step 2.

## 2. Add the shortcut to the iPhone

**Link:** *to be published.* Whoever maintains this repository builds the shortcut once (see the recipe below),
shares it with *Share → Copy iCloud Link* and puts the link here.

1. Open the link on the iPhone and tap **Add Shortcut**.
2. Run it: the first time the camera opens. Scan the QR code shown by FinanceTracker.
3. From then on: category → amount → note (optional). A notification "Added" appears at the top.

To have it at hand, long-press the shortcut and choose **Add to Home Screen**.
You can also assign it to the Action button or to *Settings → Accessibility → Touch → Back Tap*.

**If you change the categories** in the app, run the shortcut, choose **↻ Update configuration** at the bottom of the
list and scan the code again.

**If the token ends up in the wrong hands** (you shared it by mistake): in @BotFather use `/revoke` on your bot.
Then in FinanceTracker press *Disconnect the bot*, connect it with the new token and use ↻ in the shortcut.

## Recipe of the shortcut (for whoever builds it)

In the **Shortcuts** app create a shortcut called **FinanceTracker** with these actions, in this order.
"Variable" means tapping the field and choosing the given variable.

**Configuration**

1. **Get File**: service *iCloud Drive*, "Show Document Picker" **off**, path `FinanceTracker.json`,
   "Error If Not Found" **off**.
2. **If**: *File* **does not have any value**
   1. **Scan QR/Barcode**
   2. **Save File**: input *QR Code*, "Ask Where to Save" **off**, subpath `FinanceTracker.json`,
      "Overwrite If File Exists" **on**
3. **End If**
4. **Get File**: as in step 1, but with "Error If Not Found" **on**.
5. **Get Dictionary from Input**: input *File*
6. **Set Variable**: name `Config`, value *Dictionary*

**Choosing the category**

7. **Get Dictionary Value**: *Value* for the key `categorie` in `Config` (the key is the same in every language)
8. **Add to Variable**: *Dictionary Value* to `Choices`
9. **Text**: `↻ Update configuration`
10. **Add to Variable**: *Text* to `Choices`
11. **Choose from List**: `Choices`, prompt `Category`
12. **Set Variable**: name `Category`, value *Chosen Item*
13. **If**: `Category` **is** `↻ Update configuration`
    1. **Scan QR/Barcode**
    2. **Save File**: as in step 2 (same path, overwrite on)
    3. **Show Notification**: `Configuration updated`
    4. **Stop This Shortcut**
14. **End If**

**Amount and note**

15. **Ask for Input**: type **Number**, prompt `Amount`, decimals allowed, negatives no
16. **Set Variable**: name `Amount`, value *Provided Input*
17. **Ask for Input**: type **Text**, prompt `Note (optional)`
18. **Set Variable**: name `Note`, value *Provided Input*
19. **Text**: `Category` `; ` `Amount` `; ` `Note`, that is the three variables separated by semicolon and space
    (e.g. `Groceries; 12.5; bread`). The semicolon avoids confusion with the decimal comma.
20. **Set Variable**: name `Message`, value *Text*

**Sending**

21. **Get Dictionary Value**: *Value* for the key `token` in `Config`, then **Set Variable** `Token`
22. **Get Dictionary Value**: *Value* for the key `chat` in `Config`, then **Set Variable** `Chat`
23. **Get Contents of URL**:
    - URL: `https://api.telegram.org/bot` + variable `Token` + `/sendMessage` (joined, no spaces)
    - Method: **POST**. Request body: **JSON**, with two Text fields: `chat_id` = `Chat`, `text` = `Message`
24. **Show Notification**: `Added: ` + `Message`

Try the shortcut with your QR code. Then share it (*Share → Copy iCloud Link*) and put the link above.
The link contains only the actions: token and chat stay in each person's `FinanceTracker.json` file.

### What is in the QR code

A JSON text with the bot token, the chat identifier (Bot API) and the categories, expenses first:

```json
{"v":1,"token":"123456789:AAH…","chat":"-1001234567890","categorie":["Home","Groceries","…","Salary"]}
```
