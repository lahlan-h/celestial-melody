package scene

// milkyWayPages lists the designs of the galaxy as a part of the solar-system page, with that page's widgets and
// time over it and stars that flash now and then, which the owner is to choose from.
var milkyWayPages = []milkyWayPage{
	{name: "instead", make: newMilkyWayPageInstead, clipBegins: 1980, moments: []milkyWayMoment{
		{"a star at the height of its flash", 227},
		{"the minute turning, unmarked", 600},
		{"a star flashing in the outer arms", 1673},
		{"the hour turning, unmarked", 2400},
		{"a star flashing near the core", 2564},
		{"a star flashing far out", 5273},
	}},
	{name: "home", make: newMilkyWayPageHome, clipBegins: 2140, moments: []milkyWayMoment{
		{"a star at the height of its flash", 435},
		{"another star at the height of its flash", 1146},
		{"the sun at the height of its flash as a minute turns", 608},
		{"the sun flares on the hour", 2412},
		{"the hour's light crosses the galaxy", 2445},
		{"the hour's light reaches the far side", 2480},
		{"the time turns gold", 2530},
	}},
	{name: "fullframe", make: newMilkyWayPageFullframe, clipBegins: 2270, moments: []milkyWayMoment{
		{"a star at the height of its explosion", 3890},
		{"the same star sinking through rose", 3970},
		{"the minute turning", 605},
		{"the hour turning, with the core at its largest", 2460},
		{"the hour turning, with the time gilded", 2495},
	}},
	{name: "backdrop", make: newMilkyWayPageBackdrop, clipBegins: 2250, moments: []milkyWayMoment{
		{"a minute turning", 607}, {"a star at the height of its flash", 1140}, {"the hour turning", 2412},
		{"the ring of the hour on its way out", 2440}, {"the ring at the foot", 2475},
	}},
	{name: "pullback", make: newMilkyWayPagePullback, clipBegins: 1260, moments: []milkyWayMoment{
		{"a minute turning over the planets", 608},
		{"the solar system growing small", 1420},
		{"its last light, and the galaxy coming out of the dark", 1455},
		{"the galaxy drawing together", 1500},
		{"a star at the height of its flash", 1612},
		{"another", 1858},
		{"the hour turning, in our sun", 2410},
		{"the time turning gold", 2500},
		{"the view falling in again", 3110},
		{"a minute turning in our sun", 6008},
	}},
}
