package com.steelmate.admin.controller;

import com.fasterxml.jackson.databind.ObjectMapper;
import com.steelmate.application.service.QuoteService;
import com.steelmate.domain.model.quote.Quote;
import com.steelmate.domain.model.quote.QuoteItem;
import org.junit.jupiter.api.Test;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.test.autoconfigure.web.servlet.WebMvcTest;
import org.springframework.boot.test.mock.mockito.MockBean;
import org.springframework.http.MediaType;
import org.springframework.test.web.servlet.MockMvc;

import java.math.BigDecimal;
import java.util.Collections;

import static org.mockito.ArgumentMatchers.any;
import static org.mockito.Mockito.doNothing;
import static org.mockito.Mockito.when;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.jsonPath;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

@WebMvcTest(QuoteController.class)
public class QuoteControllerTest {

    @Autowired
    private MockMvc mockMvc;

    @MockBean
    private QuoteService quoteService;

    @Autowired
    private ObjectMapper objectMapper;

    @Test
    public void testSaveQuote() throws Exception {
        Quote quote = new Quote();
        quote.setCustomerName("Test Customer");
        quote.setItems(Collections.emptyList());

        doNothing().when(quoteService).saveQuote(any(Quote.class));

        mockMvc.perform(post("/api/v1/quotes")
                .contentType(MediaType.APPLICATION_JSON)
                .content(objectMapper.writeValueAsString(quote)))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.code").value(200));
    }

    @Test
    public void testGetQuote() throws Exception {
        Quote quote = new Quote();
        quote.setId(1L);
        quote.setCustomerName("Test Customer");

        when(quoteService.getQuoteById(1L)).thenReturn(quote);

        mockMvc.perform(get("/api/v1/quotes/1"))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.data.id").value(1))
                .andExpect(jsonPath("$.data.customerName").value("Test Customer"));
    }

    @Test
    public void testCalculateCompositePrice() throws Exception {
        QuoteItem item = new QuoteItem();
        item.setProductId(1L);
        item.setTargetWeight(new BigDecimal("100"));

        doNothing().when(quoteService).calculateCompositePrice(any(QuoteItem.class));

        mockMvc.perform(post("/api/v1/quotes/calculate")
                .contentType(MediaType.APPLICATION_JSON)
                .content(objectMapper.writeValueAsString(item)))
                .andExpect(status().isOk())
                .andExpect(jsonPath("$.code").value(200));
    }
}
