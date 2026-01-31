# Senior Design Project
## Status Update \#3
30 January 2025

Assel Aljazwe \
Keifer Buss \
Daniel Collins \
Ishita Patel \
Megan Rose

## For each group member:
### Assel Alijazwe
1. Tasks Completed:
  - Started building the Wyoming restaurant + menu datasets, focusing heavily on Laramie and also Cheyenne
  - Researched which APIs best fit Go4Food to replace/limit scraping and improve reliability
    - Found Google Places/Maps as the main API for: restaurant discovery from user search/location, distance, hours, contact info, and place data
    - Searched for menu-provider sources/APIs such as Toast and SinglePlatform for menu inputs
  - Started estimating costs and budget for APIs, webhosting, webscraping, and any subscriptions
2. My hopes/plans:
  - Use Google Places/Maps to find restaurants from the user’s search.
  - Use scrapers + AI parsing to collect menus and store them in MySQL.
  - Host everything on AWS Lightsail. Keep costs controlled with caching.

### Daniel Collins
1. Recap
* Researched Data Storage of other members pertaining to the industry(i.e looking at how other industry leaders store their data) and plan a database around that information. Additionally construct an initial data set to use during the introductory stages of development. 
2. Tasks Completed
* Completed a small set of data from two Laramie restaurants to use as a test data set.
    * Spent 4-5 hours initially constructing a partial data set. During the first meeting, we talked about different parameters and after consultation, spent another 2-3 hours refining the data into a 3 column structure of (`restaurant_name`, `item_name`, and `price`) with 275 entries from just 2 restaurants.
* Completed research into data storage by the industry.
    * Spent 2 hours researching the different schemas used by open source developers (which is the closest you can get to the industry standard. 
    * During this time, there was also lots of information collected about various APIs used to collect the data to go into the various databases, so that is bonus information collected. Currently waiting to see what kind of data we can get through data acquisition methods, however I now have a good idea of what our database should look like in practice.
* #### Bonus:
    * Additionally completed discussions and research into budgeting due to unforeseen funding opportunities. 
        * This took about 2-3 hours of combined research and group meeting time.
3. Plans for Next Two Weeks
* Wait to hear back about funding, but in the mean time, update local codebase to match the most current version from github (as there was some restructuring that happened).
* Begin constructing the actual database based on the plans done this week using both the small data set that is being used for experimentation in addition to manually looking up data on the internet.
    * Note: The manual lookup is only temporary until we can get rudenentary information collect going.
* Potentially help implement a structure for data collection using some of the free methods we have to work with currently.

### Keifer Buss
1.) My plans included:
- Defining scoring parameters
- Adding a scoring algorithm
- Learning Go
- Implementing parallel mergesort

2.) Tasks completed:

  A: Descriptions
  - Obtained beginner understanding of Go by implementing recursive merge-sort (~2 hours)
  - Realized the recursive implementation was infeasible for threads 20 seconds afterwards
  - Re-implemented mergesort iteratively, preparing it for basic thread implementation (~2 hours)
  - Learned how to start threads and basic countdown blocking in Go: 1 hour

  B: Metrics:
  In total, I contributed maybe around 5-6 hours of work spread across 2 weeks. Final line count of code/comments to prepare parallel iterative mergesort is ~130.

  C: It turns out that taking 5 other upper-division STEM classes also bottlenecks time for me to work on the project. The search bar is going to make scoring a complete pain unless we manage to miraculously work machine learning into prompts, so the scoring algorithm is going to be rather convoluted.

3.) For the next two weeks, I'm planning on figuring out Go regex, implementing input sanitization, and implementing a (very basic) filter-based scoring algorithm.

### Ishita Patel
1. Recap:
- The plan for the last two weeks was mainly to get a basic website set up to start adding functionality to it. Alongside that, we discussed getting docker set up and running correctly to allow us to run the frontend and the backend. We also discussed working on the budget separately to come together.
2. Tasks Completed:
  
   A) The installation of docker with a successful attempt at running the current frontend and backend were completed with the help of Megan. Something that wasn't initially part of the plan, but we ended up discussing were some discrepancies with how the sorting of items will occur. We decided to use exclusion when using the main page filters and then sorting by distance as a default. This lead to the need of a sort by button, which put us back to the UI prototype and resulted in some button rearranging ideas for where to best put a sort by button. Additionally, we also had some confusion about the dietary restriction and allergen filters, so I was thinking about ways to change the filters. I changed a little bit about how the filters would be displayed such as creating a filter that is specifically no meat rather than pescatarian as it is a dietary restriction that is not very commonly known. Lastly, I did some research into a budget for the donor funding, by looking into some Web Scrapping applications and usage of Google API's, which we further discussed together.

   B) Meeting count of 3 with the whole group and 1 additional one where I met with Megan to discuss a little about the UI. Hours put in excluding the meetings would be approximately 3 hours.

   C) The portion of the initial task that remains to be completed would be just adding the features to the frontend like the filters button and the search bar. This part is incomplete at the time of writing this as the initial website and docker set up was just completed and now the next steps can be started.
3. Next 2 Weeks:
- Within the next 2 weeks the task is to get a basic landing page completed as well as starting some of the other pages in the UI.

### Megan Rose
1. I planned on creating a very basic program that contains a working Go backend, a working React frontend, and Docker up and running to run images. I also investigated budget information related to web hosting, specifically looking into AWS.  

2. a) I developed a simple application with a functional backend and frontend. The backend, written in Go, runs inside a Docker container and is accessible via localhost on port 8080. This includes two endpoints: /hello, which returns a simple Hello World message and /health which returns the health status. For the frontend, I used Vite to create a basic React application. When running, it displays the default components provided by the initial React setup. Initially, I created separate Dockerfiles for the frontend and backend so I could test each component independently. After verifying that both worked correctly, I added a Docker Compose file to allow both services to run together as Docker images. The Dockerfiles are still in each service to allow for future testing of each one. In addition, I researched web hosting services, specifically AWS, and attempted to find pricing, although it was difficult to find a set price. 

b) I spent approximately 5-6 hours working these past 2 weeks. Much of this time was spent learning how the different components fit together, reading documentation, setting up the React application, and installing/updating what I needed to start. We also had 3 group meetings within the past 2 weeks to talk about a plan, our tasks for the week, and other miscellaneous items related to our project and schedules. Ishita and I also met and talked about a UI component. 

c) I feel I worked on the tasks planned. 

3. Over the next two weeks, I plan to focus on integrating the frontend with the backend, creating a very basic homepage, and helping group members with their tasks if needed. 



### As a group:

1. There are no major changes, however, one deviation which is good is we recently have been told about potential funding that may open more doors for our project since we have been looking into API's, webscraping tools, and web hosting.

2. Confidence Levels:

   Assel: 4.5/5

   Daniel: 3.7/5

   Keifer: 3/5

   Ishita: 3.8/5

   Megan: 4.5/5

   Average: 3.9/5
