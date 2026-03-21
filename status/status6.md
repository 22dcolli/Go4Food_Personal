# Senior Design Project
## Status Update \#6
20 March 2026

Assel Aljazwe \
Keifer Buss \
Daniel Collins \
Ishita Patel \
Megan Rose

## For each group member:
### Assel Alijazwe
Assel Aljazwe

1. **Recap:**
      - The original plan for the last two weeks was to finalize the database architecture and push our Google Places data discovery past its initial limits to capture all local dining options. Additionally, it was planned to shift focus toward the frontend by setting up the initial results page and integrating the Google Maps API to visually plot the restaurant data we have gathered as pins on the map.

2. **Tasks Completed:**

   - **Results Page Setup:** Built the frontend layout for the results page so users can clearly see recommended restaurants and safe menu items after searching their desired item.

   - **Google Maps Integration:** Retreived the official Google Maps API key and successfully connected it to the results page to automatically drop pins based on the user's search results.
     
   - **Data Pipeline Review:** Conducted a quick sweep of our scraping pipeline to make sure the geographic data (latitude and longitude) we are pulling will plug perfectly into the new map interface.

- **Current Blockers:**
   - **Debugging and MVP Prep.** Our main hurdle right now is tracking down and fixing major bugs across the platform. We are heavily focused on ensuring the Minimum Viable Product (MVP) is completely stable, functional, and bug-free before we add anything else.

3. **Plan for the next 2 Weeks:**

   - **Finalize the Project:** Shift all efforts toward wrapping up the project for completion. This involves locking in the code, polishing the user interface, and ensuring all core MVP features are perfectly tied together and ready to go.
     
   - **Complete Presentation:** Begin working on outlining and designing the presentation alongside my team members to ensure we are prepared to present to our mentors.

### Daniel Collins
1. Recap
    * The original plan for the last 2 weeks was to complete all necessary purchases, make sure the email remained functional, and to work with Assel to combine progress on the data acquisition pipeline.
2. Tasks Completed
    * All necessary purchases for the MVP were made.
        * This task can be considered a success, but was a smaller task as there were only a few purchases that slipped through the initial purchasing round.
            * As a note, this may need to be revisited as most of the purchases are on a subscription based model and will most likely need to be refreshed at the end of their respective month long billing periods.
            * This was budgeted for and the various services were all recorded for the future upkeep and eventual cancellation at the end of the project window.
    * With some trouble shooting and continuous use, the email has remained open and usable.
        * This can be considered a success in full for now.
    * Combined progress on data acquisition pipeline with Assel.
        * This can only be a partial success for a few reasons.
        * After having a meeting with Assel, we finalized the outline of the pipeline. Then Assel handed off his skeletal pipeline structure to me so he could assist the group with other tasks. As of now the pipeline can obtain a list of the restaurants within Laramie with a higher degree of accuracy than initially. This is done by taking information from more than one source and creating a canonical list through checking certain metrics which indicate whether or not a restaurant is closed or not. Additionally the adapter to take the final data set and put it within the database eventually has also been set up but not tested due to the blockers.
        * The primary reason for the combination only being a partial success is due to the scraping of the food items themselves which can be considered the primary blocker during this 2 week period. Initial structure works to some degree, but lacks accuracy in a few points in addition to taking a large amount of time. With some additional research, I have been testing out different scraping methods for the restaurant data we have found initially, but the menus are so varied in state that a singular method has not worked for all menus. Additional time and effort have been spent trying to combine methodologies that were originally planned(ScraperAPI and AWSTextract) in addition to some time being spent on newer methodologies which were discovered with the additional research as more standard in the GO language in particular(Colly and chromedp). Troubleshooting all the issues that have popped up regarding getting the food items is the reason for the pipeline not being completed.
    * Overall I would consider the 2 week period mostly successful, with a total of around 30 hours spent on code or research.
3. Plan for the next 2 Weeks
    * I will spend even more time trying to troubleshoot the last set of issues with the food item recognition and then wire the pipeline back into the backend portion of our application. After that point, I will look to see what other tasks are required to complete or MVP and try to help out with completing those. Then finally, I will discuss with the group to see if any of our stretch goals can be met.



### Keifer Buss
1.) Recap of my plans:
- Completing, refining algorithms with search input
- Handling incomplete data
- Figuring out logistics of sorting entries

2.) Tasks completed:

  A: Description:
  I implemented most of the scoring algorithm when we require multiple metrics. Sorting results by best match in one metric is simple; we can sort by each entry's metric value. However, this gets more convoluted as multiple metrics are considered -- what happens when someone types "cheapest ___ near me?" How does one factor distance and price here?
  
  Ultimately, I decided to implement this by a combination of 0-100 scores from each metric. This assumes **each metric is considered equally**. However, each metric can have different distributions of data, so we need a different model for each distribution.

  We decided to shrink the metrics to sort by in favor of the minimum viable product, so only two metrics needed to be considered here: price and distance. For distance, the area a restaurant could be in increases quadratically as the distance increases (because the area of a circle $A = \pi r ^ 2$), so the score could decrease quadratically from 100 to 0 (i.e. $100r^{-2}$) as the distance from the user $r$ increases. For price, I used a logistic curve to determine the score (taking the form of $100 / (1 + \exp(p))$ because the price is not necessarily bounded. We can transform the model to be linear in producing a transformed output variable and obtain model coefficients based on two points from our dataset. Because the dataset is likely very sparse and subject to outliers and missing data, I used the median and first/third quartiles as reference points. Obtaining this model is not computationally expensive (because we're only obtaining linear model parameters), so we can do it on a search-by-search basis. I have implemented obtaining the model for price score, but only conceptualized that of distance score.

  Moreover, I completed functionality of capturing a list of entries based on regex input. After some research and testing, it turns out that subgroup captures in OR clauses will capture nil strings as a group if the input matches only one part of the OR clause in the regex pattern. This enabled me to isolate functionality of appending captured subgroups of one regex clause into a list and use it for detecting allergens in the search bar (e.g. "allergic to \_\_\_\_" or "\_\_\_\_-free").

  Finally, as the team began creating the connections between the search page and the results page, I adjusted my algorithms to conform with the backend functions.

  In preparation for the group presentation, I created and shared the group presentation with the group.

  B: Metrics:
  In total, I contributed around 15 hours of work spread across 2 weeks. Changed line count of code/comments is ~300.

  C: Blockers:
  Of course, I didn't get everything done.

  First, I think I'm running into an issue with burnout. This is not specific to this project, but it's occurring with all of my classes in general. I will talk to my group about this and try to see if I can get help with connecting my ideas to the backend. I really do not want to be the person that rides off the work of everyone else, so I'll try to get some help with my group in my future plans.

  Next, I was not in Laramie during spring break, so I was not able to test which results appeared in the list. This left me hesitant to connect my code to the backend because I would not be able to test it in the application.

  Also, I got sick last Friday, so that didn't help matters either.

3.) Further plans:
The implementation of modeling distance score appears to be structurally identical to that of modeling price score, so I first plan on completing that. Then, I need to account for cases where data is missing (i.e., the result contains null values). Afterwards, I want to test the scoring with some toy examples before finally integrating it into the backend. Then, I want to start working on the presentation (which may involve extensive formatting to develop a professional tone).

### Ishita Patel
1. Recap
- The goal was to keep working on the profile page and trying to get more of the user profile side worked on, like the sign in or create an account functionality to be able to save filter preferences. Also, to keep working on the styling and find out what looks like the best layout.
2. Tasks Completed:
  
     A) In the time since the last standup document, I have been able to complete lots of mini tasks and the goal that was set to be completed. I created pop ups for create an account and sign in, with button functionality for each pop up. I created a timed pop up that locks the user out of the profile page functionality until they sign in or create an account basically to prevent them from saving their filters and limiting them to per session filters. I created a log out button that just signs them out. I worked on creating all the other pages and routing them, so when we hit enter the result display page is entered, and then the buttons in settings like favorites, disclaimer, and contact us. After deciding to add the dietary restrictions and allergens to home page filter tab, I went ahead and added them there below the distance and price and then got them structured in two columns, with a message below informing the user to save those filters to sign in at the profile with the profile icon linked for ease of use. I realized when navigating pages, the distance, price, other filters, and the user search don't save, so I worked on using session storage to make sure when navigating around pages, the values entered stay where they need to. With this, I worked on much of the navigation logic, ensuring when we enter a new page, that the link gets swapped out for a food finder link to let the user go back. While further working on this, I realized we needed a way to remember what food finder page the user came from, so if the user was on the results page and then went to profile, we would want the food finder button to bring them back to the results page instead of the home page. I decided to use session storage to remember what food page the user was on as it fit into the current logic scheme the best. I also acted as merge leader occasionally, helping to merge, verify, debug, and comment on pull requests, which took some time to understand why something was working on one computer, but not on another occasionally. I did a ton of CSS work on all the pop ups, some buttons, and on the settings side bar. I created a way to toggle password visibility, as I type in passwords incorrect all the time. I changed the "Back" button to a right pointing arrow on the settings side bar, which I may still change in the future since I'm not entirely sure on the alignment right now, but it looks better than previosuly, so I have left it for now. Lastly, I changed the sizing of all the text and icons on the settings bar, changing the hover color and having the buttons move slightly up for animation. Overall, it has felt like a pretty successful few weeks seeing frontend pages reach completion!
  
      B) Since the standup, I have spent about 25 hours approximately. From what I can remember, I believe I was able to attend one group meeting and was gone for a conference for most of last week, so we didn't schedule a group meeting then. We did talk a little after senior design as usual to discuss some things to clarify.

     C) There weren't any planned tasks on my part that weren't completed in terms of the goal that was set to work on. CSS styling will remain an ongoing goal, especially with user testing and as feedback from others starts getting incorporated! Assel took on the task of the results page work, which meant I was able to focus on the CSS instead of adding components to that page, which was helpful as I was unable to work during the days I was traveling.

3. Next 2 Weeks:
   - The goal is to continue working on styling and making sure everything looks good. I want to add some text that I am missing, and maybe look for fonts that fit the theme. Also, adding some gopher images we had generated during our meeting to some of the extra pages to help break up the text!

### Megan Rose
1. I planned on working on passing information via query parameters and also hoped to find a way to have an admin access page.

2. 

a) While looking at the GitHub commits, I first worked on adding functionality so the parameters were being passed to the backend as query parameters, which was helpful when adding additional parameters. I then fixed and organized the restaurant endpoints, and made sure it had the same structure as the profile endpoints for consistency. I then added the login endpoint. Since user data should be more secure than passing it through a query parameter, POST was used as the HTTP method, and when it needed validation, password hashing was added. To make the login more secure, JWT was added to create a token, and when we needed the user ID later on for things like user allergen information, we could decode the token of the current (signed in) user for the user ID through the payload. For login validation, the password hash that is stored in the database was then compared to the user entered password that was hashed. I also added API calls for creating a user, this was done by getting the user entered information and passing it to the backend to store in the database to be later accessed. I then added backend and frontend logic so the user can save allergen information, press a button to save preferences, which then will be added to the database. This push also included then being able to view the allergen information, the allergen information can also be updated. The allergen information was passed through the same query parameters. I then fixed how allergens were being passed in the handlers to the queries. With this then the backend logic was changed in the queries to exclude or include certain allergens or dietary restrictions. With this, I also approved pull requests and tried to be available to answer any questions. I also helped fix the issue Ishita ran into, so we could get the program to run on her computer.

b) I worked for an estimated 28 hours. Keifer and I met with our mentor, and we had a group meeting to discuss tasks remaining for our MVP and talking about the project in general. We also talked after senior design.

c) I did not complete the task I planned on of adding an admin access page, the tasks listed took precedence as they were more related to the MVP I felt.

3. In the next 2 weeks stretch, I plan on finishing any remaining MVP tasks. If there are no tasks to complete to achieve an MVP, I hope to look and speak with my group on stretch goals we may be able to complete. I also plan on working on the presentation.



### As a group:

1. We switched from an option of having multiple preferences to one for now, which meant removing the preference buttons and leaving only the save preference button in the profile page. No further changes or deviations!
2. Confidence Levels:

   Assel: 5/5

   Daniel: 3.6/5

   Keifer: 4/5

   Ishita: 4.2/5

   Megan: 4.5/5

   Average: 4.26/5

