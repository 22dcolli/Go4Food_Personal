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


### Ishita Patel


### Megan Rose
1. I planned on working on passing information via query parameters and also hoped to find a way to have an admin access page.

2. 

a) While looking at the GitHub commits, I first worked on adding functionality so the parameters were being passed to the backend as query parameters, which was helpful when adding additional parameters. I then fixed and organized the restaurant endpoints, and made sure it had the same structure as the profile endpoints for consistency. I then added the login endpoint. Since user data should be more secure than passing it through a query parameter, POST was used as the HTTP method, and when it needed validation, password hashing was added. To make the login more secure, JWT was added to create a token, and when we needed the user ID later on for things like user allergen information, we could decode the token of the current (signed in) user for the user ID through the payload. For login validation, the password hash that is stored in the database was then compared to the user entered password that was hashed. I also added API calls for creating a user, this was done by getting the user entered information and passing it to the backend to store in the database to be later accessed. I then added backend and frontend logic so the user can save allergen information, press a button to save preferences, which then will be added to the database. This push also included then being able to view the allergen information, the allergen information can also be updated. The allergen information was passed through the same query parameters. I then fixed how allergens were being passed in the handlers to the queries. With this then the backend logic was changed in the queries to exclude or include certain allergens or dietary restrictions. With this, I also approved pull requests and tried to be available to answer any questions. I also helped fix the issue Ishita ran into, so we could get the program to run on her computer.

b) I worked for an estimated 28 hours. Keifer and I met with our mentor, and we had a group meeting to discuss tasks remaining for our MVP and talking about the project in general. We also talked after senior design.

c) I did not complete the task I planned on of adding an admin access page, the tasks listed took precedence as they were more related to the MVP I felt.

3. In the next 2 weeks stretch, I plan on finishing any remaining MVP tasks. If there are no tasks to complete to achieve an MVP, I hope to look and speak with my group on stretch goals we may be able to complete. I also plan on working on the presentation.



### As a group:

1. 
2. Confidence Levels:

   Assel: /5

   Daniel: 3.6/5

   Keifer: /5

   Ishita: /5

   Megan: 4.5/5

   Average: /5

