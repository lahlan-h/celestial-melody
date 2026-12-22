package quotes

import "github.com/lahlan-h/celestial-melody/internal/scene"

// all holds every quote, by author and then by the work it is from. Each line was checked against the
// text of that work at Project Gutenberg. A speaker's words are sometimes joined across a "he said", and
// lines of verse are run together, but no words are changed. Every author had died by 1950.
//
// The display's font has no accents and no curly marks, so names and dashes are written without them.
var all = []scene.Quote{
	// Alice's Adventures in Wonderland
	{Text: "We're all mad here.", Author: "Lewis Carroll"},
	{Text: "Curiouser and curiouser!", Author: "Lewis Carroll"},
	{Text: "Begin at the beginning, and go on till you come to the end: then stop.", Author: "Lewis Carroll"},
	{Text: "It's no use going back to yesterday, because I was a different person then.", Author: "Lewis Carroll"},
	{Text: "Everything's got a moral, if only you can find it.", Author: "Lewis Carroll"},
	{Text: "Take care of the sense, and the sounds will take care of themselves.", Author: "Lewis Carroll"},
	{Text: "What is the use of a book without pictures or conversations?", Author: "Lewis Carroll"},
	{Text: "No wise fish would go anywhere without a porpoise.", Author: "Lewis Carroll"},
	// Through the Looking-Glass
	{Text: "Sometimes I've believed as many as six impossible things before breakfast.", Author: "Lewis Carroll"},
	{Text: "It's a poor sort of memory that only works backwards.", Author: "Lewis Carroll"},
	{Text: "It takes all the running you can do, to keep in the same place.", Author: "Lewis Carroll"},
	{Text: "One can't believe impossible things.", Author: "Lewis Carroll"},
	{Text: "If you'll believe in me, I'll believe in you.", Author: "Lewis Carroll"},
	// Northanger Abbey
	{Text: "The person, be it gentleman or lady, who has not pleasure in a good novel, must be intolerably stupid.", Author: "Jane Austen"},
	{Text: "If adventures will not befall a young lady in her own village, she must seek them abroad.", Author: "Jane Austen"},
	{Text: "Friendship is certainly the finest balm for the pangs of disappointed love.", Author: "Jane Austen"},
	// Pride and Prejudice
	{Text: "For what do we live, but to make sport for our neighbours, and laugh at them in our turn?", Author: "Jane Austen"},
	{Text: "Till this moment, I never knew myself.", Author: "Jane Austen"},
	{Text: "I declare, after all, there is no enjoyment like reading!", Author: "Jane Austen"},
	{Text: "Think only of the past as its remembrance gives you pleasure.", Author: "Jane Austen"},
	{Text: "What are men to rocks and mountains?", Author: "Jane Austen"},
	{Text: "Laugh as much as you choose, but you will not laugh me out of my opinion.", Author: "Jane Austen"},
	// Emma
	{Text: "There is nothing like staying at home for real comfort.", Author: "Jane Austen"},
	{Text: "One half of the world cannot understand the pleasures of the other.", Author: "Jane Austen"},
	{Text: "If I loved you less, I might be able to talk about it more.", Author: "Jane Austen"},
	{Text: "Silly things do cease to be silly if they are done by sensible people in an impudent way.", Author: "Jane Austen"},
	{Text: "Surprizes are foolish things. The pleasure is not enhanced, and the inconvenience is often considerable.", Author: "Jane Austen"},
	// Mansfield Park
	{Text: "To sit in the shade on a fine day, and look upon verdure, is the most perfect refreshment.", Author: "Jane Austen"},
	{Text: "We have all a better guide in ourselves, if we would attend to it, than any other person can be.", Author: "Jane Austen"},
	{Text: "Nothing ever fatigues me but doing what I do not like.", Author: "Jane Austen"},
	// Persuasion
	{Text: "How quick come the reasons for approving what we like!", Author: "Jane Austen"},
	// Sense and Sensibility
	{Text: "Know your own happiness. You want nothing but patience.", Author: "Jane Austen"},
	{Text: "It is not time or opportunity that is to determine intimacy; - it is disposition alone.", Author: "Jane Austen"},
	// Walden
	{Text: "Simplicity, simplicity, simplicity!", Author: "Henry David Thoreau"},
	{Text: "I had three chairs in my house; one for solitude, two for friendship, three for society.", Author: "Henry David Thoreau"},
	{Text: "Time is but the stream I go a-fishing in.", Author: "Henry David Thoreau"},
	{Text: "Only that day dawns to which we are awake.", Author: "Henry David Thoreau"},
	{Text: "The sun is but a morning star.", Author: "Henry David Thoreau"},
	{Text: "If you have built castles in the air, your work need not be lost; that is where they should be.", Author: "Henry David Thoreau"},
	{Text: "A lake is the landscape's most beautiful and expressive feature.", Author: "Henry David Thoreau"},
	{Text: "Heaven is under our feet as well as over our heads.", Author: "Henry David Thoreau"},
	{Text: "Beware of all enterprises that require new clothes.", Author: "Henry David Thoreau"},
	{Text: "We need the tonic of wildness.", Author: "Henry David Thoreau"},
	{Text: "The cost of a thing is the amount of what I will call life which is required to be exchanged for it.", Author: "Henry David Thoreau"},
	{Text: "A man is rich in proportion to the number of things which he can afford to let alone.", Author: "Henry David Thoreau"},
	{Text: "Books are the treasured wealth of the world and the fit inheritance of generations and nations.", Author: "Henry David Thoreau"},
	{Text: "However mean your life is, meet it and live it; do not shun it and call it hard names.", Author: "Henry David Thoreau"},
	{Text: "To affect the quality of the day, that is the highest of arts.", Author: "Henry David Thoreau"},
	{Text: "Things do not change; we change.", Author: "Henry David Thoreau"},
	// Walking
	{Text: "All good things are wild and free.", Author: "Henry David Thoreau"},
	{Text: "In Wildness is the preservation of the World.", Author: "Henry David Thoreau"},
	{Text: "We hug the earth - how rarely we mount!", Author: "Henry David Thoreau"},
	// Essays: First Series
	{Text: "A foolish consistency is the hobgoblin of little minds.", Author: "Ralph Waldo Emerson"},
	{Text: "Nothing great was ever achieved without enthusiasm.", Author: "Ralph Waldo Emerson"},
	{Text: "The only way to have a friend is to be one.", Author: "Ralph Waldo Emerson"},
	{Text: "A friend may well be reckoned the masterpiece of nature.", Author: "Ralph Waldo Emerson"},
	{Text: "Trust thyself: every heart vibrates to that iron string.", Author: "Ralph Waldo Emerson"},
	{Text: "To be great is to be misunderstood.", Author: "Ralph Waldo Emerson"},
	{Text: "Insist on yourself; never imitate.", Author: "Ralph Waldo Emerson"},
	{Text: "Though we travel the world over to find the beautiful, we must carry it with us, or we find it not.", Author: "Ralph Waldo Emerson"},
	{Text: "In skating over thin ice our safety is in our speed.", Author: "Ralph Waldo Emerson"},
	{Text: "A friend is a person with whom I may be sincere.", Author: "Ralph Waldo Emerson"},
	{Text: "All mankind love a lover.", Author: "Ralph Waldo Emerson"},
	{Text: "Life is a series of surprises.", Author: "Ralph Waldo Emerson"},
	// Essays: Second Series
	{Text: "Flowers and fruits are always fit presents.", Author: "Ralph Waldo Emerson"},
	{Text: "The only gift is a portion of thyself.", Author: "Ralph Waldo Emerson"},
	{Text: "To fill the hour, - that is happiness.", Author: "Ralph Waldo Emerson"},
	{Text: "The reward of a thing well done, is to have done it.", Author: "Ralph Waldo Emerson"},
	// Poems
	{Text: "Earth laughs in flowers.", Author: "Ralph Waldo Emerson"},
	{Text: "Beauty is its own excuse for being.", Author: "Ralph Waldo Emerson"},
	// Leaves of Grass
	{Text: "I am large, I contain multitudes.", Author: "Walt Whitman"},
	{Text: "I exist as I am, that is enough.", Author: "Walt Whitman"},
	{Text: "A morning-glory at my window satisfies me more than the metaphysics of books.", Author: "Walt Whitman"},
	{Text: "Why, who makes much of a miracle? As to me I know of nothing else but miracles.", Author: "Walt Whitman"},
	{Text: "I believe a leaf of grass is no less than the journey work of the stars.", Author: "Walt Whitman"},
	{Text: "To me every hour of the light and dark is a miracle, every cubic inch of space is a miracle.", Author: "Walt Whitman"},
	{Text: "Happiness, knowledge, not in another place but this place, not for another hour but this hour.", Author: "Walt Whitman"},
	{Text: "Afoot and light-hearted I take to the open road.", Author: "Walt Whitman"},
	{Text: "I loafe and invite my soul.", Author: "Walt Whitman"},
	{Text: "Let your soul stand cool and composed before a million universes.", Author: "Walt Whitman"},
	{Text: "Henceforth I ask not good-fortune, I myself am good-fortune.", Author: "Walt Whitman"},
	{Text: "I am larger, better than I thought, I did not know I held so much goodness.", Author: "Walt Whitman"},
	// The Importance of Being Earnest
	{Text: "The truth is rarely pure and never simple.", Author: "Oscar Wilde"},
	{Text: "I never travel without my diary. One should always have something sensational to read in the train.", Author: "Oscar Wilde"},
	{Text: "Memory, my dear Cecily, is the diary that we all carry about with us.", Author: "Oscar Wilde"},
	{Text: "I hate people who are not serious about meals. It is so shallow of them.", Author: "Oscar Wilde"},
	{Text: "In matters of grave importance, style, not sincerity is the vital thing.", Author: "Oscar Wilde"},
	// Lady Windermere's Fan
	{Text: "We are all in the gutter, but some of us are looking at the stars.", Author: "Oscar Wilde"},
	{Text: "I can resist everything except temptation.", Author: "Oscar Wilde"},
	{Text: "Experience is the name every one gives to their mistakes.", Author: "Oscar Wilde"},
	{Text: "Life is far too important a thing ever to talk seriously about it.", Author: "Oscar Wilde"},
	// An Ideal Husband
	{Text: "To love oneself is the beginning of a lifelong romance.", Author: "Oscar Wilde"},
	{Text: "I love talking about nothing, father. It is the only thing I know anything about.", Author: "Oscar Wilde"},
	{Text: "Only dull people are brilliant at breakfast.", Author: "Oscar Wilde"},
	// A Woman of No Importance
	{Text: "After a good dinner one can forgive anybody, even one's own relations.", Author: "Oscar Wilde"},
	{Text: "Moderation is a fatal thing. Nothing succeeds like excess.", Author: "Oscar Wilde"},
	// The Picture of Dorian Gray
	{Text: "There is only one thing in the world worse than being talked about, and that is not being talked about.", Author: "Oscar Wilde"},
	{Text: "Punctuality is the thief of time.", Author: "Oscar Wilde"},
	{Text: "I adore simple pleasures. They are the last refuge of the complex.", Author: "Oscar Wilde"},
	{Text: "To get back one's youth, one has merely to repeat one's follies.", Author: "Oscar Wilde"},
	// Following the Equator
	{Text: "Truth is stranger than fiction, but it is because Fiction is obliged to stick to possibilities; Truth isn't.", Author: "Mark Twain"},
	{Text: "Truth is the most valuable thing we have. Let us economize it.", Author: "Mark Twain"},
	{Text: "Every one is a moon, and has a dark side which he never shows to anybody.", Author: "Mark Twain"},
	{Text: "Man is the Only Animal that Blushes. Or needs to.", Author: "Mark Twain"},
	{Text: "Noise proves nothing. Often a hen who has merely laid an egg cackles as if she had laid an asteroid.", Author: "Mark Twain"},
	{Text: "Grief can take care of itself; but to get the full value of a joy you must have somebody to divide it with.", Author: "Mark Twain"},
	{Text: "It is easier to stay out than get out.", Author: "Mark Twain"},
	{Text: "We should be careful to get out of an experience only the wisdom that is in it - and stop there.", Author: "Mark Twain"},
	// Pudd'nhead Wilson
	{Text: "When angry, count four; when very angry, swear.", Author: "Mark Twain"},
	{Text: "Few things are harder to put up with than the annoyance of a good example.", Author: "Mark Twain"},
	{Text: "Cauliflower is nothing but cabbage with a college education.", Author: "Mark Twain"},
	{Text: "Nothing so needs reforming as other people's habits.", Author: "Mark Twain"},
	{Text: "Training is everything. The peach was once a bitter almond.", Author: "Mark Twain"},
	{Text: "Courage is resistance to fear, mastery of fear - not absence of fear.", Author: "Mark Twain"},
	// The Adventures of Tom Sawyer
	{Text: "Play consists of whatever a body is not obliged to do.", Author: "Mark Twain"},
	// Adventures of Huckleberry Finn
	{Text: "We said there warn't no home like a raft, after all.", Author: "Mark Twain"},
	// The Innocents Abroad
	{Text: "Travel is fatal to prejudice, bigotry and narrow-mindedness.", Author: "Mark Twain"},
	// A Christmas Carol
	{Text: "There is nothing in the world so irresistibly contagious as laughter and good-humour.", Author: "Charles Dickens"},
	{Text: "I will honour Christmas in my heart, and try to keep it all the year.", Author: "Charles Dickens"},
	// David Copperfield
	{Text: "Never do tomorrow what you can do today. Procrastination is the thief of time. Collar him!", Author: "Charles Dickens"},
	{Text: "Trifles make the sum of life.", Author: "Charles Dickens"},
	{Text: "A loving heart was better and stronger than wisdom.", Author: "Charles Dickens"},
	// Our Mutual Friend
	{Text: "No one is useless in this world who lightens the burden of it for any one else.", Author: "Charles Dickens"},
	{Text: "Have a heart that never hardens, and a temper that never tires, and a touch that never hurts.", Author: "Charles Dickens"},
	// Great Expectations
	{Text: "Take nothing on its looks; take everything on evidence. There's no better rule.", Author: "Charles Dickens"},
	{Text: "Ask no questions, and you'll be told no lies.", Author: "Charles Dickens"},
	{Text: "What larks!", Author: "Charles Dickens"},
	// The Pickwick Papers
	{Text: "There are dark shadows on the earth, but its lights are stronger in the contrast.", Author: "Charles Dickens"},
	// A Midsummer Night's Dream
	{Text: "The course of true love never did run smooth.", Author: "William Shakespeare"},
	{Text: "Though she be but little, she is fierce.", Author: "William Shakespeare"},
	{Text: "Love looks not with the eyes, but with the mind.", Author: "William Shakespeare"},
	{Text: "Lord, what fools these mortals be!", Author: "William Shakespeare"},
	// Julius Caesar
	{Text: "There is a tide in the affairs of men which, taken at the flood, leads on to fortune.", Author: "William Shakespeare"},
	// As You Like It
	{Text: "All the world's a stage, and all the men and women merely players.", Author: "William Shakespeare"},
	{Text: "The fool doth think he is wise, but the wise man knows himself to be a fool.", Author: "William Shakespeare"},
	{Text: "I had rather have a fool to make me merry than experience to make me sad.", Author: "William Shakespeare"},
	// Hamlet
	{Text: "Brevity is the soul of wit.", Author: "William Shakespeare"},
	{Text: "This above all: to thine own self be true.", Author: "William Shakespeare"},
	{Text: "There are more things in heaven and earth, Horatio, than are dreamt of in your philosophy.", Author: "William Shakespeare"},
	{Text: "We know what we are, but know not what we may be.", Author: "William Shakespeare"},
	{Text: "Give every man thine ear, but few thy voice.", Author: "William Shakespeare"},
	// The Tempest
	{Text: "O brave new world, that has such people in't!", Author: "William Shakespeare"},
	{Text: "We are such stuff as dreams are made on.", Author: "William Shakespeare"},
	{Text: "What's past is prologue.", Author: "William Shakespeare"},
	// Twelfth Night
	{Text: "If music be the food of love, play on.", Author: "William Shakespeare"},
	{Text: "Better a witty fool than a foolish wit.", Author: "William Shakespeare"},
	{Text: "Dost thou think, because thou art virtuous, there shall be no more cakes and ale?", Author: "William Shakespeare"},
	// All's Well That Ends Well
	{Text: "Love all, trust a few, do wrong to none.", Author: "William Shakespeare"},
	// The Merchant of Venice
	{Text: "How far that little candle throws his beams! So shines a good deed in a naughty world.", Author: "William Shakespeare"},
	{Text: "With mirth and laughter let old wrinkles come.", Author: "William Shakespeare"},
	// Troilus and Cressida
	{Text: "One touch of nature makes the whole world kin.", Author: "William Shakespeare"},
	// Henry IV, Part 1
	{Text: "If all the year were playing holidays, to sport would be as tedious as to work.", Author: "William Shakespeare"},
	// The Winter's Tale
	{Text: "A merry heart goes all the day, your sad tires in a mile-a.", Author: "William Shakespeare"},
	// Much Ado About Nothing
	{Text: "I do love nothing in the world so well as you: is not that strange?", Author: "William Shakespeare"},
	// Poems
	{Text: "Hope is the thing with feathers that perches in the soul.", Author: "Emily Dickinson"},
	{Text: "I'm nobody! Who are you?", Author: "Emily Dickinson"},
	{Text: "To make a prairie it takes a clover and one bee.", Author: "Emily Dickinson"},
	{Text: "There is no frigate like a book to take us lands away.", Author: "Emily Dickinson"},
	{Text: "We never know how high we are till we are called to rise.", Author: "Emily Dickinson"},
	{Text: "Not knowing when the dawn will come I open every door.", Author: "Emily Dickinson"},
	{Text: "If I can stop one heart from breaking, I shall not live in vain.", Author: "Emily Dickinson"},
	{Text: "Inebriate of air am I, and debauchee of dew.", Author: "Emily Dickinson"},
	{Text: "A word is dead when it is said, some say. I say it just begins to live that day.", Author: "Emily Dickinson"},
	{Text: "The pedigree of honey does not concern the bee.", Author: "Emily Dickinson"},
	{Text: "A light exists in spring not present on the year at any other period.", Author: "Emily Dickinson"},
	// Thoughts (tr. George Long)
	{Text: "The universe is transformation: life is opinion.", Author: "Marcus Aurelius"},
	{Text: "The best way of avenging thyself is not to become like the wrong-doer.", Author: "Marcus Aurelius"},
	{Text: "Very little indeed is necessary for living a happy life.", Author: "Marcus Aurelius"},
	{Text: "Look within. Within is the fountain of good, and it will ever bubble up, if thou wilt ever dig.", Author: "Marcus Aurelius"},
	{Text: "Adorn thyself with simplicity and modesty.", Author: "Marcus Aurelius"},
	{Text: "How much trouble he avoids who does not look to see what his neighbor says or does or thinks.", Author: "Marcus Aurelius"},
	{Text: "Such as are thy habitual thoughts, such also will be the character of thy mind.", Author: "Marcus Aurelius"},
	// Essays (tr. Charles Cotton)
	{Text: "When I play with my cat who knows whether I do not make her more sport than she makes me?", Author: "Michel de Montaigne"},
	{Text: "The greatest thing in the world is for a man to know that he is his own.", Author: "Michel de Montaigne"},
	{Text: "I speak truth, not so much as I would, but as much as I dare.", Author: "Michel de Montaigne"},
	// Essays
	{Text: "A crowd is not company.", Author: "Francis Bacon"},
	{Text: "Some books are to be tasted, others to be swallowed, and some few to be chewed and digested.", Author: "Francis Bacon"},
	{Text: "Reading maketh a full man; conference a ready man; and writing an exact man.", Author: "Francis Bacon"},
	{Text: "He that will not apply new remedies must expect new evils.", Author: "Francis Bacon"},
	{Text: "God Almighty first planted a garden. And indeed it is the purest of human pleasures.", Author: "Francis Bacon"},
	{Text: "There is no excellent beauty that hath not some strangeness in the proportion.", Author: "Francis Bacon"},
	// Middlemarch
	{Text: "What do we live for, if it is not to make life less difficult to each other?", Author: "George Eliot"},
	{Text: "It is a narrow mind which cannot look at a subject from various points of view.", Author: "George Eliot"},
	{Text: "The growing good of the world is partly dependent on unhistoric acts.", Author: "George Eliot"},
	// Adam Bede
	{Text: "It's them as take advantage that get advantage i' this world.", Author: "George Eliot"},
	// Mr. Gilfil's Love Story
	{Text: "Animals are such agreeable friends - they ask no questions, they pass no criticisms.", Author: "George Eliot"},
	// Daniel Deronda
	{Text: "A difference of taste in jokes is a great strain on the affections.", Author: "George Eliot"},
	{Text: "There is a great deal of unmapped country within us.", Author: "George Eliot"},
	// The Mill on the Floss
	{Text: "We could never have loved the earth so well if we had had no childhood in it.", Author: "George Eliot"},
	// Travels with a Donkey
	{Text: "I travel not to go anywhere, but to go. I travel for travel's sake. The great affair is to move.", Author: "Robert Louis Stevenson"},
	// Virginibus Puerisque
	{Text: "To travel hopefully is a better thing than to arrive.", Author: "Robert Louis Stevenson"},
	{Text: "There is no duty we so much underrate as the duty of being happy.", Author: "Robert Louis Stevenson"},
	{Text: "Books are good enough in their own way, but they are a mighty bloodless substitute for life.", Author: "Robert Louis Stevenson"},
	// A Child's Garden of Verses
	{Text: "The world is so full of a number of things, I'm sure we should all be as happy as kings.", Author: "Robert Louis Stevenson"},
	// The Wind in the Willows
	{Text: "There is nothing - absolute nothing - half so much worth doing as simply messing about in boats.", Author: "Kenneth Grahame"},
	{Text: "Here to-day, up and off to somewhere else to-morrow! Travel, change, interest, excitement!", Author: "Kenneth Grahame"},
	{Text: "Take the Adventure, heed the call, now ere the irrevocable moment passes!", Author: "Kenneth Grahame"},
	{Text: "After all, the best part of a holiday is perhaps not so much to be resting yourself, as to see all the other fellows busy working.", Author: "Kenneth Grahame"},
	// Anne of Green Gables
	{Text: "Isn't it splendid to think of all the things there are to find out about?", Author: "L. M. Montgomery"},
	{Text: "I'm so glad I live in a world where there are Octobers.", Author: "L. M. Montgomery"},
	{Text: "Isn't it nice to think that tomorrow is a new day with no mistakes in it yet?", Author: "L. M. Montgomery"},
	{Text: "It's delightful to have ambitions. I'm so glad I have such a lot.", Author: "L. M. Montgomery"},
	{Text: "Kindred spirits are not so scarce as I used to think.", Author: "L. M. Montgomery"},
	{Text: "Looking forward to things is half the pleasure of them.", Author: "L. M. Montgomery"},
	{Text: "Dear old world, you are very lovely, and I am glad to be alive in you.", Author: "L. M. Montgomery"},
	{Text: "There's such a lot of different Annes in me.", Author: "L. M. Montgomery"},
	// Anne of Avonlea
	{Text: "One can't get over the habit of being a little girl all at once.", Author: "L. M. Montgomery"},
	// Anne of the Island
	{Text: "Laugh at your mistakes but learn from them, joke over your troubles but gather strength from them.", Author: "L. M. Montgomery"},
	{Text: "Humor is the spiciest condiment in the feast of existence.", Author: "L. M. Montgomery"},
	// Little Women
	{Text: "I'm not afraid of storms, for I'm learning how to sail my ship.", Author: "Louisa May Alcott"},
	{Text: "Love is a great beautifier.", Author: "Louisa May Alcott"},
	{Text: "I like good strong words that mean something.", Author: "Louisa May Alcott"},
	// The Secret Garden
	{Text: "Might I have a bit of earth?", Author: "Frances Hodgson Burnett"},
	{Text: "Where you tend a rose, my lad, a thistle cannot grow.", Author: "Frances Hodgson Burnett"},
	// A Little Princess
	{Text: "Perhaps to be able to learn things quickly isn't everything. To be kind is worth a great deal to other people.", Author: "Frances Hodgson Burnett"},
	// Orthodoxy
	{Text: "Angels can fly because they can take themselves lightly.", Author: "G. K. Chesterton"},
	{Text: "The poet only asks to get his head into the heavens.", Author: "G. K. Chesterton"},
	// Tremendous Trifles
	{Text: "The world will never starve for want of wonders; but only for want of wonder.", Author: "G. K. Chesterton"},
	{Text: "Misers get up early in the morning; and burglars, I am informed, get up the night before.", Author: "G. K. Chesterton"},
	// Heretics
	{Text: "There is no such thing on earth as an uninteresting subject; the only thing that can exist is an uninterested person.", Author: "G. K. Chesterton"},
	// All Things Considered
	{Text: "An adventure is only an inconvenience rightly considered.", Author: "G. K. Chesterton"},
	// What's Wrong with the World
	{Text: "If a thing is worth doing, it is worth doing badly.", Author: "G. K. Chesterton"},
	// Alarms and Discursions
	{Text: "Poets have been mysteriously silent on the subject of cheese.", Author: "G. K. Chesterton"},
	// Three Men in a Boat
	{Text: "I like work: it fascinates me. I can sit and look at it for hours.", Author: "Jerome K. Jerome"},
	{Text: "We must not think of the things we could do with, but only of the things that we can't do without.", Author: "Jerome K. Jerome"},
	{Text: "Let your boat of life be light, packed with only what you need.", Author: "Jerome K. Jerome"},
	// Idle Thoughts of an Idle Fellow
	{Text: "It is impossible to enjoy idling thoroughly unless one has plenty of work to do.", Author: "Jerome K. Jerome"},
	{Text: "Idleness, like kisses, to be sweet must be stolen.", Author: "Jerome K. Jerome"},
	// Endymion
	{Text: "A thing of beauty is a joy for ever.", Author: "John Keats"},
	// Poems
	{Text: "Beauty is truth, truth beauty.", Author: "John Keats"},
	{Text: "Heard melodies are sweet, but those unheard are sweeter.", Author: "John Keats"},
	// The Marriage of Heaven and Hell
	{Text: "Eternity is in love with the productions of time.", Author: "William Blake"},
	{Text: "What is now proved was once only imagined.", Author: "William Blake"},
	{Text: "Exuberance is Beauty.", Author: "William Blake"},
	{Text: "Energy is Eternal Delight.", Author: "William Blake"},
	{Text: "The busy bee has no time for sorrow.", Author: "William Blake"},
	{Text: "No bird soars too high if he soars with his own wings.", Author: "William Blake"},
	{Text: "If the fool would persist in his folly he would become wise.", Author: "William Blake"},
	// My First Summer in the Sierra
	{Text: "When we try to pick out anything by itself, we find it hitched to everything else in the universe.", Author: "John Muir"},
	// Our National Parks
	{Text: "Climb the mountains and get their good tidings.", Author: "John Muir"},
	{Text: "Going to the mountains is going home.", Author: "John Muir"},
	// Steep Trails
	{Text: "In every walk with Nature one receives far more than he seeks.", Author: "John Muir"},
	// The Origin of Species
	{Text: "There is grandeur in this view of life.", Author: "Charles Darwin"},
	// An Essay on Criticism
	{Text: "To err is human, to forgive, divine.", Author: "Alexander Pope"},
	{Text: "A little learning is a dangerous thing.", Author: "Alexander Pope"},
	// An Essay on Man
	{Text: "Hope springs eternal in the human breast.", Author: "Alexander Pope"},
	// Don Quixote (tr. John Ormsby)
	{Text: "Tell me what company thou keepest, and I'll tell thee what thou art.", Author: "Miguel de Cervantes"},
	{Text: "Until death it's all life.", Author: "Miguel de Cervantes"},
	{Text: "There is no book so bad but it has something good in it.", Author: "Miguel de Cervantes"},
	// Tao Te Ching (tr. James Legge)
	{Text: "The journey of a thousand li commenced with a single step.", Author: "Lao Tzu"},
	{Text: "He who knows other men is discerning; he who knows himself is intelligent.", Author: "Lao Tzu"},
	{Text: "The highest excellence is like that of water.", Author: "Lao Tzu"},
	{Text: "He who is satisfied with his lot is rich.", Author: "Lao Tzu"},
	// The Analects (tr. James Legge)
	{Text: "Is it not delightful to have friends coming from distant quarters?", Author: "Confucius"},
	{Text: "The wise find pleasure in water; the virtuous find pleasure in hills.", Author: "Confucius"},
	{Text: "Virtue is not left to stand alone. He who practises it will have neighbors.", Author: "Confucius"},
	// Rubaiyat (tr. Edward FitzGerald)
	{Text: "Ah, fill the Cup: what boots it to repeat how Time is slipping underneath our Feet.", Author: "Omar Khayyam"},
	// The Prophet
	{Text: "Let there be spaces in your togetherness.", Author: "Kahlil Gibran"},
	{Text: "Work is love made visible.", Author: "Kahlil Gibran"},
	{Text: "Your children are not your children. They are the sons and daughters of Life's longing for itself.", Author: "Kahlil Gibran"},
	{Text: "You give but little when you give of your possessions. It is when you give of yourself that you truly give.", Author: "Kahlil Gibran"},
	{Text: "In the dew of little things the heart finds its morning and is refreshed.", Author: "Kahlil Gibran"},
	{Text: "Forget not that the earth delights to feel your bare feet and the winds long to play with your hair.", Author: "Kahlil Gibran"},
	// Stray Birds
	{Text: "If you shed tears when you miss the sun, you also miss the stars.", Author: "Rabindranath Tagore"},
	{Text: "Let me not put myself wrongly to my world and set it against me.", Author: "Rabindranath Tagore"},
	{Text: "We read the world wrong and say that it deceives us.", Author: "Rabindranath Tagore"},
	{Text: "The bird wishes it were a cloud. The cloud wishes it were a bird.", Author: "Rabindranath Tagore"},
	{Text: "By plucking her petals you do not gather the beauty of the flower.", Author: "Rabindranath Tagore"},
	{Text: "The world puts off its mask of vastness to its lover. It becomes small as one song, as one kiss of the eternal.", Author: "Rabindranath Tagore"},
	{Text: "Man is a born child, his power is the power of growth.", Author: "Rabindranath Tagore"},
	{Text: "The great earth makes herself hospitable with the help of the grass.", Author: "Rabindranath Tagore"},
	{Text: "We come nearest to the great when we are great in humility.", Author: "Rabindranath Tagore"},
	{Text: "If you shut your door to all errors truth will be shut out.", Author: "Rabindranath Tagore"},
	{Text: "He who wants to do good knocks at the gate; he who loves finds the gate open.", Author: "Rabindranath Tagore"},
	{Text: "Clouds come floating into my life from other days no longer to shed rain or usher storm but to give colour to my sunset sky.", Author: "Rabindranath Tagore"},
	// The Book of Tea
	{Text: "Meanwhile, let us have a sip of tea.", Author: "Okakura Kakuzo"},
	{Text: "Let us dream of evanescence, and linger in the beautiful foolishness of things.", Author: "Okakura Kakuzo"},
	{Text: "In joy or sadness, flowers are our constant friends.", Author: "Okakura Kakuzo"},
	// The Great Gatsby
	{Text: "Life starts all over again when it gets crisp in the fall.", Author: "F. Scott Fitzgerald"},
	{Text: "So we beat on, boats against the current, borne back ceaselessly into the past.", Author: "F. Scott Fitzgerald"},
	// The Wonderful Wizard of Oz
	{Text: "There is no place like home.", Author: "L. Frank Baum"},
	{Text: "Experience is the only thing that brings knowledge, and the longer you are on earth the more experience you are sure to get.", Author: "L. Frank Baum"},
	{Text: "True courage is in facing danger when you are afraid.", Author: "L. Frank Baum"},
	// Peter Pan
	{Text: "Second to the right, and straight on till morning.", Author: "J. M. Barrie"},
	{Text: "When the first baby laughed for the first time, its laugh broke into a thousand pieces.", Author: "J. M. Barrie"},
	{Text: "All children, except one, grow up.", Author: "J. M. Barrie"},
	{Text: "I'm youth, I'm joy. I'm a little bird that has broken out of the egg.", Author: "J. M. Barrie"},
	// The Little White Bird
	{Text: "The moment you doubt whether you can fly, you cease forever to be able to do it.", Author: "J. M. Barrie"},
	{Text: "The reason birds can fly and we can't is simply that they have perfect faith, for to have faith is to have wings.", Author: "J. M. Barrie"},
	// Just So Stories
	{Text: "I am the Cat who walks by himself, and all places are alike to me.", Author: "Rudyard Kipling"},
	{Text: "I keep six honest serving-men: (They taught me all I knew).", Author: "Rudyard Kipling"},
	// The Adventures of Sherlock Holmes
	{Text: "It is a capital mistake to theorise before one has data.", Author: "Arthur Conan Doyle"},
	{Text: "You see, but you do not observe.", Author: "Arthur Conan Doyle"},
	{Text: "Life is infinitely stranger than anything which the mind of man could invent.", Author: "Arthur Conan Doyle"},
	{Text: "The little things are infinitely the most important.", Author: "Arthur Conan Doyle"},
	{Text: "There is nothing more deceptive than an obvious fact.", Author: "Arthur Conan Doyle"},
	// The Hound of the Baskervilles
	{Text: "The world is full of obvious things which nobody by any chance ever observes.", Author: "Arthur Conan Doyle"},
	// The Valley of Fear
	{Text: "Mediocrity knows nothing higher than itself; but talent instantly recognizes genius.", Author: "Arthur Conan Doyle"},
	// Twenty Thousand Leagues under the Sea
	{Text: "The sea is everything.", Author: "Jules Verne"},
	// Moby-Dick
	{Text: "It is not down in any map; true places never are.", Author: "Herman Melville"},
	{Text: "I know not all that may be coming, but be it what it will, I'll go to it laughing.", Author: "Herman Melville"},
	// Jane Eyre
	{Text: "I am no bird; and no net ensnares me.", Author: "Charlotte Bronte"},
	{Text: "I would always rather be happy than dignified.", Author: "Charlotte Bronte"},
	// Wuthering Heights
	{Text: "Whatever our souls are made of, his and mine are the same.", Author: "Emily Bronte"},
	// Cranford
	{Text: "I'll not listen to reason. Reason always means what someone else has got to say.", Author: "Elizabeth Gaskell"},
	{Text: "A man is so in the way in the house!", Author: "Elizabeth Gaskell"},
	// The Essays of Elia
	{Text: "Credulity is the man's weakness, but the child's strength.", Author: "Charles Lamb"},
	// The Devil's Dictionary
	{Text: "Patience, n. A minor form of despair, disguised as a virtue.", Author: "Ambrose Bierce"},
	{Text: "Once, adv. Enough.", Author: "Ambrose Bierce"},
	{Text: "Bore, n. A person who talks when you wish him to listen.", Author: "Ambrose Bierce"},
	{Text: "Year, n. A period of three hundred and sixty-five disappointments.", Author: "Ambrose Bierce"},
	{Text: "Day, n. A period of twenty-four hours, mostly misspent.", Author: "Ambrose Bierce"},
	// Reginald
	{Text: "The cook was a good cook, as cooks go; and as cooks go she went.", Author: "Saki"},
	// Beasts and Super-Beasts
	{Text: "Romance at short notice was her speciality.", Author: "Saki"},
	// Love Songs
	{Text: "Life has loveliness to sell, all beautiful and splendid things.", Author: "Sara Teasdale"},
	{Text: "Spend all you have for loveliness, buy it and never count the cost.", Author: "Sara Teasdale"},
	// Second April
	{Text: "There isn't a train I wouldn't take, no matter where it's going.", Author: "Edna St. Vincent Millay"},
	// A Few Figs from Thistles
	{Text: "We were very tired, we were very merry - we had gone back and forth all night on the ferry.", Author: "Edna St. Vincent Millay"},
	{Text: "My candle burns at both ends; it will not last the night.", Author: "Edna St. Vincent Millay"},
	{Text: "Safe upon the solid rock the ugly houses stand: come and see my shining palace built upon the sand!", Author: "Edna St. Vincent Millay"},
	// Renascence
	{Text: "The world stands out on either side no wider than the heart is wide.", Author: "Edna St. Vincent Millay"},
	{Text: "O world, I cannot hold thee close enough!", Author: "Edna St. Vincent Millay"},
	// Nonsense Books
	{Text: "They dined on mince and slices of quince, which they ate with a runcible spoon.", Author: "Edward Lear"},
	{Text: "Far and few, far and few, are the lands where the Jumblies live.", Author: "Edward Lear"},
	// Andrea del Sarto; Home-Thoughts, from Abroad; Rabbi Ben Ezra
	{Text: "Ah, but a man's reach should exceed his grasp, or what's a heaven for?", Author: "Robert Browning"},
	{Text: "Oh, to be in England now that April's there.", Author: "Robert Browning"},
	{Text: "Grow old along with me! The best is yet to be.", Author: "Robert Browning"},
	// Rasselas
	{Text: "Nothing will ever be attempted, if all possible objections must be first overcome.", Author: "Samuel Johnson"},
	// Boswell's Life of Johnson
	{Text: "When a man is tired of London, he is tired of life.", Author: "Samuel Johnson"},
	{Text: "A man, Sir, should keep his friendship in constant repair.", Author: "Samuel Johnson"},
	// Poems
	{Text: "To strive, to seek, to find, and not to yield.", Author: "Alfred, Lord Tennyson"},
	{Text: "Come, my friends, 'tis not too late to seek a newer world.", Author: "Alfred, Lord Tennyson"},
	{Text: "I am a part of all that I have met.", Author: "Alfred, Lord Tennyson"},
	// Complete Poetical Works
	{Text: "O, Wind, if Winter comes, can Spring be far behind?", Author: "Percy Bysshe Shelley"},
	{Text: "Our sweetest songs are those that tell of saddest thought.", Author: "Percy Bysshe Shelley"},
	// Childe Harold's Pilgrimage
	{Text: "There is a pleasure in the pathless woods, there is a rapture on the lonely shore.", Author: "Lord Byron"},
	// Poems and Songs
	{Text: "The best-laid schemes o' mice an' men gang aft agley.", Author: "Robert Burns"},
	// The Way to Wealth
	{Text: "Little strokes fell great oaks.", Author: "Benjamin Franklin"},
	// The Sketch Book
	{Text: "A tart temper never mellows with age.", Author: "Washington Irving"},
	// Tristram Shandy
	{Text: "Digressions, incontestably, are the sunshine; - they are the life, the soul of reading!", Author: "Laurence Sterne"},
	// Five Children and It
	{Text: "Grown-up people find it very difficult to believe really wonderful things, unless they have what they call proof.", Author: "Edith Nesbit"},
	// War and Peace (tr. Louise and Aylmer Maude)
	{Text: "If no one fought except on his own conviction, there would be no wars.", Author: "Leo Tolstoy"},
	// Poems
	{Text: "There lives the dearest freshness deep down things.", Author: "Gerard Manley Hopkins"},
	{Text: "Nothing is so beautiful as spring.", Author: "Gerard Manley Hopkins"},
	{Text: "Long live the weeds and the wilderness yet.", Author: "Gerard Manley Hopkins"},
	// Artemis to Actaeon
	{Text: "There are two ways of spreading light: to be the candle or the mirror that reflects it.", Author: "Edith Wharton"},
	// The Compleat Angler
	{Text: "I love such mirth as does not make friends ashamed to look upon one another next morning.", Author: "Izaak Walton"},
	{Text: "Good company and good discourse are the very sinews of virtue.", Author: "Izaak Walton"},
	// Candide
	{Text: "Let us cultivate our garden.", Author: "Voltaire"},
	// Les Miserables (tr. Isabel F. Hapgood)
	{Text: "To love, or to have loved, - this suffices.", Author: "Victor Hugo"},
	{Text: "A smile is the same as sunshine; it banishes winter from the human countenance.", Author: "Victor Hugo"},
	{Text: "The supreme happiness of life consists in the conviction that one is loved.", Author: "Victor Hugo"},
	// The Renaissance
	{Text: "To burn always with this hard, gemlike flame, to maintain this ecstasy, is success in life.", Author: "Walter Pater"},
	{Text: "All art constantly aspires towards the condition of music.", Author: "Walter Pater"},
	// Devotions
	{Text: "No man is an island, entire of itself.", Author: "John Donne"},
	// Hesperides
	{Text: "Gather ye rosebuds while ye may.", Author: "Robert Herrick"},
	// The Tale of the Flopsy Bunnies
	{Text: "It is said that the effect of eating too much lettuce is \"soporific.\"", Author: "Beatrix Potter"},
	// Goblin Market
	{Text: "There is no friend like a sister in calm or stormy weather.", Author: "Christina Rossetti"},
	// Poems
	{Text: "My heart is like a singing bird.", Author: "Christina Rossetti"},
	// Lyrical Ballads
	{Text: "Come forth into the light of things, let Nature be your teacher.", Author: "William Wordsworth"},
	// Poems in Two Volumes, Volume 2
	{Text: "The Child is Father of the Man.", Author: "William Wordsworth"},
	{Text: "My heart leaps up when I behold a rainbow in the sky.", Author: "William Wordsworth"},
	{Text: "My heart with pleasure fills, and dances with the daffodils.", Author: "William Wordsworth"},
	// Poems in Two Volumes, Volume 1
	{Text: "The world is too much with us; late and soon.", Author: "William Wordsworth"},
}
